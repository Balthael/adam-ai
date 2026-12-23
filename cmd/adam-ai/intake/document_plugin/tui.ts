import { Plugin } from "@opencode/plugin/tui"
import { createEffect, createRoot } from "solid-js"
import { agent, binding, directory, emptyProposalInput, evidenceLabel, projectCookie, proofTime, receiptID, responseSlot, sha256, startHelper, tool } from "./operator.ts"

const lifetime = 120_000
const title = "Adam document association"
type View = { session: string; project: string; agent: string }
type Proposal = { message: string; call: string; deadline: number }
type Flow = { stop: () => void }
type Receipt = { ProjectKey: string; EngagementID: string; EvidenceID: string; SHA256: string; Size: number }

function validReceipt(r: Receipt | undefined): r is Receipt {
  return !!r && r.EngagementID === "demo" && sha256.test(r.ProjectKey) && receiptID.test(r.EvidenceID) &&
    sha256.test(r.SHA256) && Number.isSafeInteger(r.Size) && r.Size > 0 && r.Size <= 65536
}

function summary(r: Receipt) {
  return `Inventory (inventory.txt) → demo (draft)\nProject: ${r.ProjectKey}\nEvidence: ${r.EvidenceID}\nSize: ${r.Size} bytes\nSHA-256: ${r.SHA256}`
}

export default Plugin.define({
  id: "adam.document",
  setup(ctx) {
    if (ctx.app.version !== "2.4.3" || process.platform !== "linux") return
    const dialog = ctx.ui.dialog
    const visible = (): View | undefined => {
      const route = ctx.ui.router.current()
      const location = ctx.location ?? ctx.data.location.default()
      if (route.type !== "session" || location.directory !== directory || location.workspaceID !== undefined) return
      const s = ctx.data.session.get(route.sessionID)
      if (!s || s.id !== route.sessionID || s.parentID || !s.agent ||
          s.location.directory !== directory || s.location.workspaceID !== undefined) return
      return { session: s.id, project: s.projectID, agent: s.agent }
    }
    const same = (a?: View, b?: View) => a?.session === b?.session && a?.project === b?.project && a?.agent === b?.agent
    let view: View | undefined
    let since = Date.now()
    let pending: Proposal | undefined
    let last: string | undefined
    let active: Flow | undefined
    const observe = () => {
      const v = visible()
      if (!same(view, v)) {
        since = Date.now()
        pending = undefined
        last = undefined
        active?.stop()
        view = v
      }
      return view
    }
    const unwatch = createRoot(dispose => {
      createEffect(() => { observe() })
      return dispose
    })
    const unsubscribe = ctx.data.on("session.tool.success", event => {
      const v = observe()
      const e = event.data
      const now = Date.now()
      if (active || !v || v.agent !== agent || v.session !== e.sessionID ||
          (event.location && (event.location.directory !== directory || event.location.workspaceID !== undefined)))
        return
      try {
        const issued = proofTime(e.metadata?.adamDocumentProposal, e.sessionID, e.assistantMessageID, e.id)
        if (issued === undefined || issued <= since || issued > now || now - issued >= lifetime) return
        since = issued
        pending = { message: e.assistantMessageID, call: e.id, deadline: issued + lifetime }
      } catch {
        return
      }
    })

    function start(v: View, deadline: number) {
      let helper: ReturnType<typeof startHelper> | undefined
      let open = false
      let stale = false
      const flow = {
        stop() {
          if (stale) return
          stale = true
          clearTimeout(timer)
          helper?.close()
          if (open) dialog.clear()
        },
      }
      const timer = setTimeout(() => flow.stop(), Math.max(0, deadline - Date.now()))
      active = flow
      const current = () => !stale && active === flow && Date.now() < deadline && same(v, visible())
      const send = (request: string) => {
        if (!current()) throw Error("Stale document dialog")
        helper ??= startHelper(binding())
        return helper.send(request)
      }
      return {
        current,
        async ask<T>(ask: () => Promise<T>) {
          if (!current()) return
          open = true
          try {
            const result = await ask()
            return current() ? result : undefined
          } finally {
            open = false
          }
        },
        send,
        async query(request: string) {
          try {
            return await send(request)
          } finally {
            helper?.close()
            helper = undefined
          }
        },
        finish() {
          flow.stop()
          if (active === flow) active = undefined
        },
      }
    }

    async function prepareHTTP() {
      const v = observe()
      if (active || !v || v.agent !== agent) return
      const flow = start(v, Date.now() + lifetime)
      try {
        const slot = responseSlot(binding())
        const read = await flow.ask(() => dialog.confirm({ title: "Local response export",
          message: `Save only the selected raw HTTP/1.x response here:\n${slot}\nThe export may contain secrets and stays on disk. Read its headers locally? Nothing will be sent.`,
          label: { confirm: "Select field", cancel: "Cancel" } }))
        if (read !== true) return
        const id = await flow.ask(() => dialog.prompt({ title: "Evidence ID", description: "A non-secret label for this response." }))
        if (!id || !evidenceLabel.test(id)) return
        const name = await flow.ask(() => dialog.prompt({ title: "Cookie name", description: "Enter the name only, never the value." }))
        if (!name || !evidenceLabel.test(name)) return
        const text = projectCookie(id, name)
        await flow.ask(() => dialog.alert({ title: "Redacted HTTP evidence",
          message: `${text}\nCopy only this line into your draft to share it. Nothing was sent.` }))
      } catch {
        await flow.ask(() => dialog.alert({ title: "Evidence unavailable",
          message: "Check the private export, cookie name and installation. No response was sent." }))
      } finally {
        flow.finish()
      }
    }

    async function run(mode: "associate" | "initialize" | "verify") {
      if (active) return
      const v = observe()
      if (!v || v.agent !== agent) return
      const p = pending
      if (mode === "associate") {
        pending = undefined // A human opening (or rejecting) a proposal consumes it.
        let valid = false
        if (p && Date.now() < p.deadline) {
          const m = ctx.data.session.message.get(v.session, p.message)
          valid = !!m && m.id === p.message && m.type === "assistant" && m.agent === agent &&
            m.content.some(part => part.type === "tool" && part.name === tool && part.id === p.call &&
              part.state.status === "completed" && emptyProposalInput(part.state.input))
        }
        if (!p || !valid) {
          await dialog.alert({ title, message: "No live Adam proposal in this session." })
          return
        }
      }
      const flow = start(v, mode === "associate" ? p!.deadline : Date.now() + lifetime)
      const alert = (message: string, label = title) => flow.ask(() => dialog.alert({ title: label, message }))
      let approvedId: string | undefined
      try {
        if (mode === "initialize") {
          const yes = await flow.ask(() => dialog.confirm({ title: "Initialize synthetic demo draft?",
            message: "Register draft engagement demo. No evidence will be read or saved.", label: { confirm: "Initialize draft" } }))
          if (yes !== true) return
          const result = await flow.send("initialize-demo")
          await alert(result.status === "draft-ready" ? "demo draft is ready. No evidence was saved." : "demo draft is unavailable.")
          return
        }
        if (mode === "verify") {
          const located = await flow.query("locate")
          let id: string | undefined
          if (located.status === "located" && Array.isArray(located.matches) && located.matches.length > 0 &&
              located.matches.length <= 16 && located.matches.every(validReceipt)) {
            const matches = located.matches
            id = matches.length === 1 ? matches[0].EvidenceID : await flow.ask(() => dialog.select({
              title: "Verify Adam document receipt",
              options: matches.map(receipt => ({ title: `Inventory · ${receipt.EvidenceID}`, value: receipt.EvidenceID })),
            }))
          } else {
            const message = located.status === "references-off" ? "" : located.status === "no-intact-references"
              ? "No intact Engram references. " : "Engram references unavailable. "
            id = await flow.ask(() => dialog.prompt({ title: "Verify Adam document receipt", value: last,
              description: message + "Enter the Evidence ID from the local receipt for demo." }))
          }
          if (!id) return
          if (!receiptID.test(id)) {
            await alert("Invalid receipt ID.")
            return
          }
          const result = await flow.send("verify " + id)
          if (result.status === "verified" && result.integrity === "intact" && validReceipt(result.receipt)) {
            last = result.receipt.EvidenceID
            await alert(summary(result.receipt) + "\nLocal integrity: intact", "Adam document receipt")
          } else await alert("No intact Inventory receipt matches that ID.")
          return
        }
        const document = await flow.ask(() => dialog.select({ title: "Select synthetic document",
          options: [{ title: "Inventory (inventory.txt)", value: "inventory" }] }))
        if (document !== "inventory") return
        const engagement = await flow.ask(() => dialog.select({ title: "Select engagement",
          options: [{ title: "demo (draft)", value: "demo" }] }))
        if (engagement !== "demo") return
        const d = binding()
        const result = await flow.send("select inventory demo")
        if (result.status === "draft-unavailable") {
          await alert("demo is not ready. Use Initialize Adam demo draft separately.")
          return
        }
        const r = result.review
        if (result.status !== "review" || !validReceipt(r) || r.Document !== "inventory") throw Error("Invalid review")
        const yes = await flow.ask(() => dialog.confirm({ title: "Confirm one document association?",
          message: summary(r) + `\nDestination: ${d.Data}/adam-ai/projects/${r.ProjectKey}/engagements/demo/evidence/${r.EvidenceID}`,
          label: { confirm: "Associate document", cancel: "Cancel" } }))
        if (yes !== true) return
        approvedId = r.EvidenceID
        const saved = await flow.send("confirm")
        if (saved.status === "verified" && saved.integrity === "intact" && validReceipt(saved.receipt) &&
            saved.receipt.EvidenceID === r.EvidenceID && saved.receipt.SHA256 === r.SHA256 &&
            saved.receipt.ProjectKey === r.ProjectKey && saved.receipt.Size === r.Size) {
          last = r.EvidenceID
          const references = saved.references === "confirmed" ? "\nEngram reference: confirmed"
            : saved.references === "unconfirmed" ? "\nEngram reference: not confirmed; local copy was saved." : ""
          await alert(summary(saved.receipt) + "\nLocal integrity: intact" + references, "Adam document receipt")
        } else {
          await alert(`Association not verified. Check the local receipt before retrying.\nEvidence: ${r.EvidenceID}`)
        }
      } catch {
        await alert(approvedId
          ? `Association not verified. Check the local receipt before retrying.\nEvidence: ${approvedId}`
          : "Local document helper unavailable or changed. No approval can be reused.")
      } finally {
        flow.finish()
      }
    }
    // Engagement work: the agent drafts under adam-work/ with OpenCode's own
    // approvals; only these operator dialogs register, archive or resume.
    async function work(mode: "register" | "archive" | "resume") {
      if (active) return
      const v = observe()
      if (!v || v.agent !== agent) return
      const flow = start(v, Date.now() + lifetime)
      const label = { register: "Register Adam engagement", archive: "Archive Adam work", resume: "Resume Adam engagement" }[mode]
      const alert = (message: string) => flow.ask(() => dialog.alert({ title: label, message }))
      const why = (r: { status: string; detail?: string }) => r.detail ? `${r.status}: ${r.detail}` : r.status
      let pendingID: string | undefined
      let pendingEngagement: string | undefined
      try {
        if (mode === "register") {
          const r = await flow.send("register")
          const reg = r.registration
          if (r.status !== "registration" || !reg || !sha256.test(reg.SHA256)) {
            await alert(`No engagement draft can be registered (${why(r)}). Ask Adam to write adam-work/engagement.json.`)
            return
          }
          const e = reg.Engagement
          const options = [
            ...(e.Reference ? [{ title: `Register as approved · authorization ${e.Reference}`, value: "confirm approved" }] : []),
            { title: "Register as draft (cannot receive work)", value: "confirm draft" },
            { title: "Cancel", value: "cancel" },
          ]
          const choice = await flow.ask(() => dialog.select({
            title: `Register ${e.ID}? ${e.Name} · ${e.Client}\nObjectives: ${e.Objectives}\n` +
              `Window: ${e.Window.Start} → ${e.Window.End}\nScope include: ${e.Scope.Include.map(x => x.Value).join(", ")}\n` +
              `Scope exclude: ${e.Scope.Exclude.map(x => x.Value).join(", ") || "none"}\n` +
              `Allowed: ${e.Rules.Allowed.join(", ")} · Prohibited: ${e.Rules.Prohibited.join(", ") || "none"}\n` +
              `Scope version: ${e.Scope.Version}\nDraft SHA-256: ${reg.SHA256}`,
            options,
          }))
          if (choice !== "confirm approved" && choice !== "confirm draft") return
          const saved = await flow.send(choice)
          await alert(saved.status === "registered" && saved.engagement && saved.engagement.ID === e.ID
            ? `${saved.engagement.ID} registered as ${saved.engagement.Status}. The record is immutable.`
            : `Not registered (${why(saved)}).`)
          return
        }
        const listed = await flow.query("engagements")
        const engagements = (listed.engagements ?? []).filter(e => mode === "resume" || e.Status === "approved")
        if (listed.status !== "engagements" || engagements.length === 0) {
          await alert(mode === "archive" ? "No approved engagement in this project. Register one first." : "No engagement in this project.")
          return
        }
        const id = await flow.ask(() => dialog.select({ title: "Select engagement",
          options: engagements.map(e => ({ title: `${e.ID} · ${e.Name} (${e.Status})`, value: e.ID })) }))
        if (!id || !engagements.some(e => e.ID === id)) return
        if (mode === "resume") {
          const r = await flow.send("resume " + id)
          const review = r.resume
          if (r.status !== "resume-review" || !review || review.EngagementID !== id ||
              !review.Directory.startsWith(`adam-work/resume/${id}-`)) {
            await alert(`Nothing to resume (${why(r)}).`)
            return
          }
          const damaged = review.Records.filter(rec => rec.Integrity !== "intact").length
          const lines = review.Records.slice(0, 12).map(rec => `${rec.Kind || "?"} · ${rec.Name || rec.EvidenceID} · ${rec.Integrity}`)
          const yes = await flow.ask(() => dialog.confirm({ title: `Resume ${id}?`,
            message: `${review.Records.length} records (${damaged} not intact). ${review.Copies} Markdown copies and index.md will be written to:\n${review.Directory}\n${lines.join("\n")}`,
            label: { confirm: "Write resume", cancel: "Cancel" } }))
          if (yes !== true) return
          const done = await flow.send("confirm")
          await alert(done.status === "resumed" && done.directory
            ? `Written to ${done.directory}. In a new session, ask Adam to read ${done.directory}/index.md.`
            : `Resume not written (${why(done)}).`)
          return
        }
        const candidates = await flow.query("candidates")
        const files = candidates.files ?? []
        if (candidates.status !== "candidates" || files.length === 0) {
          await alert("No files under adam-work/. Ask Adam to draft them there first.")
          return
        }
        const path = await flow.ask(() => dialog.select({
          title: candidates.truncated ? "Select file (first 64 under adam-work/ shown; move archived files elsewhere to see more)" : "Select file",
          options: files.map(f => ({ title: `${f.Path} · ${f.Size} bytes${f.Safe ? "" : " · refused: shared, linked or too large"}`, value: f.Path })) }))
        const file = files.find(f => f.Path === path)
        if (!file) return
        if (!file.Safe) {
          await alert(`${file.Path} is group/other-writable, hard-linked or larger than 4 MiB. Fix it and retry.`)
          return
        }
        const kinds = file.Path.endsWith(".md") ? ["finding", "report", "evidence"] : ["evidence"]
        const kind = kinds.length === 1 ? kinds[0] : await flow.ask(() => dialog.select({ title: "Archive as",
          options: kinds.map(k => ({ title: k === "finding" ? "finding (candidate, not validated)" : k, value: k })) }))
        if (!kind || !kinds.includes(kind)) return
        const d = binding()
        const r = await flow.send(`archive ${id} ${kind} ${file.Path}`)
        const a = r.archive
        if (r.status !== "archive-review" || !a || a.Path !== file.Path || a.EngagementID !== id || a.Kind !== kind ||
            !receiptID.test(a.EvidenceID) || !sha256.test(a.SHA256) || !sha256.test(a.ProjectKey)) {
          await alert(`Not archivable (${why(r)}).`)
          return
        }
        const yes = await flow.ask(() => dialog.confirm({ title: "Confirm one archive?",
          message: `${a.Kind} ${a.Path} → ${a.EngagementID}\nSize: ${a.Size} bytes\nSHA-256: ${a.SHA256}\nEvidence: ${a.EvidenceID}\nDestination: ${d.Data}/adam-ai/projects/${a.ProjectKey}/engagements/${a.EngagementID}/evidence/${a.EvidenceID}`,
          label: { confirm: "Archive", cancel: "Cancel" } }))
        if (yes !== true) return
        pendingID = a.EvidenceID
        pendingEngagement = id
        const saved = await flow.send("confirm")
        const rec = saved.record
        const ok = saved.status === "archived" && rec && rec.EvidenceID === a.EvidenceID && rec.SHA256 === a.SHA256 && rec.Integrity === "intact"
        if (ok) pendingID = undefined
        await alert(ok
          ? `Archived ${a.Path} as ${a.Kind}.\nEvidence: ${rec!.EvidenceID}\nLocal integrity: intact`
          : `Archive not verified (${why(saved)}).\nEvidence: ${a.EvidenceID}` + await located(id, a.EvidenceID))
      } catch {
        await alert(pendingID && pendingEngagement
          ? `Archive not verified.\nEvidence: ${pendingID}` + await located(pendingEngagement, pendingID)
          : "Local document helper unavailable or changed. No approval can be reused.")
      } finally {
        flow.finish()
      }
    }
    // Report whether an uncertain archive was published, so it is not repeated.
    async function located(id: string, evidence: string) {
      try {
        const r = await startHelperQuery("records " + id)
        const hit = (r.records ?? []).find(rec => rec.EvidenceID === evidence)
        return hit ? `\nRecords: ${evidence} is present (${hit.Integrity}); do not archive it again.`
          : `\nRecords: ${evidence} is not present.`
      } catch {
        return "\nRecords could not be read."
      }
    }
    const startHelperQuery = async (request: string) => {
      const helper = startHelper(binding())
      try { return await helper.send(request) } finally { helper.close() }
    }
    const unbind = ctx.keymap.layer(() => ({
      mode: "global",
      commands: [
        { id: "adam.document.http-draft", title: "Prepare redacted HTTP evidence", palette: true, run: prepareHTTP },
        { id: "adam.document.associate", title: "Associate Adam document", palette: true, run: () => run("associate") },
        { id: "adam.document.initialize", title: "Initialize Adam demo draft", palette: true, run: () => run("initialize") },
        { id: "adam.document.verify", title: "Verify Adam document receipt", palette: true, run: () => run("verify") },
        { id: "adam.work.register", title: "Register Adam engagement", palette: true, run: () => work("register") },
        { id: "adam.work.archive", title: "Archive Adam work", palette: true, run: () => work("archive") },
        { id: "adam.work.resume", title: "Resume Adam engagement", palette: true, run: () => work("resume") },
      ].map(command => ({ ...command, group: "Adam", enabled: () => visible()?.agent === agent })),
    }))
    return () => {
      unbind()
      unsubscribe()
      unwatch()
      active?.stop()
    }
  },
})
