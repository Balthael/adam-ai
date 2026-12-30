// Installed by Adam-AI for every folder. It does two things:
//  1. Offers Adam's tools only to adam-orchestrator. Permission rules already
//     deny them to other agents, but a project's own settings can lift those.
//  2. Lets the operator approve an assessment once. adam_start_assessment asks
//     with the exact hosts and limits; until it expires, calls that stay inside
//     need no other prompt. Everything else asks, also with a saved approval.
// It never lifts a denial, and if this file fails OpenCode asks for each call.
// It compares what a call declares. It is not a network filter: a redirect, or
// code that builds an address at run time, can still reach another host.
import { lstatSync } from "node:fs"
import { join } from "node:path"

const owned = /^adam_(?:user_(engram|codegraph|playwright|burp|interactsh)|(engram|codegraph|playwright)_[0-9a-f]{12})_(.+)$/
const adam = "adam-orchestrator"
// Adam's Engram already belongs to the folder. A project or session name from
// the model can only be wrong, and a save that names one is lost.
const bound = ["project", "all_projects", "org", "session_id", "project_choice_reason", "recovery_token"]
const recalls = (tool: string) => {
  const m = owned.exec(tool)
  return (m?.[1] ?? m?.[2]) === "engram"
}
const without = (fields: any) => Object.fromEntries(Object.entries(fields).filter(([name]) => !bound.includes(name)))
const start = "adam_start_assessment"
const limits = { hours: 4, longest: 8, calls: 500, targets: 5, exclude: 20 }

// A port is kept only when it was written, or for a local service.
type Target = { host: string; port?: string }
type Grant = { targets: Target[]; exclude: string[]; hours: number; until: number; left: number }

const local = (host: string) =>
  /^(localhost|127\.|0\.|10\.|169\.254\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.|\[)/.test(host) || !host.includes(".")
const bare = (host: string) => host.toLowerCase().replace(/\.$/, "").replace(/^www\./, "")

function address(text: unknown) {
  if (typeof text !== "string" || text.length > 4096) return
  try {
    const scheme = /^[a-z]+:\/\//i.test(text)
    const url = new URL(scheme ? text : "http://" + text)
    if (!/^(https?|wss?):$/.test(url.protocol) || !url.hostname) return
    const usual = url.protocol === "https:" || url.protocol === "wss:" ? "443" : "80"
    return {
      host: bare(url.hostname), port: url.port || usual, path: url.pathname, user: url.username + url.password,
      written: !!url.port || (scheme && local(url.hostname)),
    }
  } catch {
    return
  }
}

const show = (t: Target) => t.host + (t.port ? ":" + t.port : "")

const name = /^(\[[0-9a-f:.]+\]|[a-z0-9_-]+(\.[a-z0-9_-]+)*)$/

// Reads the request for an approval. It must name exact hosts: the operator
// approves what the prompt shows, so nothing is widened or guessed here.
function proposal(input: any): Grant {
  const list = (value: unknown, most: number, what: string): string[] => {
    if (value === undefined) return []
    if (!Array.isArray(value) || value.length > most || value.some(v => typeof v !== "string" || !v.trim() || v.length > 300 || /[\x00-\x1f\x7f]/.test(v)))
      throw Error(`${what}: up to ${most} short texts`)
    return value.map(v => v.trim())
  }
  const targets: Target[] = []
  for (const text of list(input?.targets, limits.targets, "targets")) {
    const found = address(text)
    if (!found || found.user || !name.test(found.host)) throw Error("targets: one exact host or URL each, without wildcards or credentials")
    const target = { host: found.host, ...(found.written && { port: found.port }) }
    if (!targets.some(t => show(t) === show(target))) targets.push(target)
  }
  if (!targets.length) throw Error("targets: name at least one host")
  const wrong = "exclude: an exact host, or a path that starts with / and includes all that is under it; no other wildcards or placeholders"
  const exclude = list(input?.exclude, limits.exclude, "exclude").map(text => {
    // A path already means all that is under it, so "/admin/*" is "/admin". What
    // cannot be checked exactly is refused: it would look excluded and not be.
    const exact = text.replace(/[?#].*$/, "").replace(/(?:\/\*+)+\/?$/, "")
    const path = exact.replace(/^(?:[a-z]+:\/\/)?[^/]*/i, "").replace(/\/{2,}/g, "/").replace(/\/$/, "")
    const found = exact.startsWith("/") ? undefined : address(exact)
    if (found ? !name.test(found.host) || found.user : !/^\/+[^/]/.test(exact)) throw Error(wrong)
    if ([path, plain(path)].some(p => /[*{}<>[\]()|^$\\…]|\/:|\.{3}|\/\.{1,2}(?:\/|$)/.test(p))) throw Error(wrong)
    return path || found!.host
  })
  const hours = input?.hours ?? limits.hours
  if (typeof hours !== "number" || !(hours > 0 && hours <= limits.longest)) throw Error(`hours: more than 0, up to ${limits.longest}`)
  return { targets, exclude, hours, until: 0, left: limits.calls }
}

const describe = (g: Grant) =>
  `Approve this assessment once? Targets: ${g.targets.map(show).join(", ")}. A name includes its www. and any port.` +
  (g.exclude.length ? ` Excluded: ${g.exclude.join(", ")}.` : "") +
  ` For ${g.hours} h or ${g.left} calls in this session, without more prompts: browse and act on those hosts with Playwright,` +
  " send them single requests with Burp and read its history for them, use this folder's memory, and write notes under adam-work/." +
  " Still asks: another host, Interactsh, Burp settings, uploads, and DELETE, PUT or PATCH requests." +
  " A link or a redirect can open another host; acting there asks." +
  " Adam asks you in the conversation before demonstrating an impact. Revoke with /adam-revoke."

function inside(grant: Grant, text: unknown) {
  const where = address(text)
  if (!where || grant.exclude.includes(where.host)) return false
  return grant.targets.some(t => t.host === where.host && (t.port ? t.port === where.port : !local(t.host) || /^(80|443)$/.test(where.port)))
}

const url = (grant: Grant, value: unknown) => /^https?:\/\//i.test(String(value)) && inside(grant, value)

const strings = (value: unknown): string[] =>
  typeof value === "string" ? [value] : value && typeof value === "object" ? Object.entries(value).flatMap(([k, v]) => [k, ...strings(v)]) : []

// Text as a server would read it: percent-decoded, in lower case and with one
// kind of slash. Both sides of a comparison go through here.
function plain(text: string) {
  text = Buffer.from(text.toLowerCase()).toString("latin1")
  for (let i = 0; i < 3; i++) text = text.replace(/%([0-9a-f]{2})/g, (_, hex) => String.fromCharCode(parseInt(hex, 16)))
  return text.replace(/\\/g, "/").toLowerCase()
}

// The path that the server ends up with.
function resolved(text: string) {
  text = text.replace(/\/(?:\.?\/)+/g, "/")
  for (let last = ""; last !== text; ) {
    last = text
    text = text.replace(/\/(?!\.\.\/)[^/\s"'`?#]+\/\.\.(?=\/)/, "")
  }
  return text
}

const literal = (text: string) => text.replace(/[^\w-]/g, "\\$&")

function excluded(grant: Grant, input: unknown) {
  if (!grant.exclude.length) return false
  const written = plain(strings(input).join("\n"))
  return grant.exclude.some(x => {
    const path = /^\/+(.*?)\/*$/.exec(plain(x))
    const find = path ? "[/\"'`]" + literal(path[1]) + "(?![\\w-])" : "(?<![\\w.-])(?:www\\.)?" + literal(x) + "(?![\\w-]|\\.\\w)"
    return [written, resolved(written)].some(text => new RegExp(find).test(text))
  })
}

// DELETE, PUT and PATCH, also when a header or a field asks for them.
const override = (input: unknown) =>
  /(?:x-http-method(?:-override)?|x-method-override|_method)[\s:=,"'`]+(?:delete|put|patch)\b/.test(plain(strings(input).join("\n")))

// Every absolute address written in the code must be an approved host.
function code(grant: Grant, value: unknown) {
  if (typeof value !== "string") return false
  const text = value.replace(/\\(?:x([0-9a-f]{2})|u([0-9a-f]{4})|u\{([0-9a-f]{1,6})\}|([^]))/gi, (_, x, u, long, other) => {
    const n = parseInt(x ?? u ?? long ?? "", 16)
    return other ?? (n <= 0x10ffff ? String.fromCodePoint(n) : " ")
  })
  if (/["'`](?:DELETE|PUT|PATCH)["'`]/i.test(text) || override(text) || excluded(grant, text)) return false
  for (const m of text.matchAll(/(?:\b(https?|wss?):[\\/]*|[\\/]{2})([^\s"'`\\/?#]+)/gi)) {
    if (!m[1] && !m[2].includes(".") && !/["'`]/.test(text[m.index - 1] ?? "")) continue // a comment
    if (m[2] === "www.w3.org") continue // XML namespaces
    // What precedes an @ is not the host.
    if (m[2].includes("@") || !inside(grant, (m[1] ?? "https") + "://" + m[2].replace(/[),;]+$/, ""))) return false
  }
  return true
}

// A body with another request in it could reach the server as one.
const second = (body: string) => /\w[ \t]+\S.*[ \t]HTTP\/\d/i.test(body)

// Burp sends what the request says, so its method and every host it names count.
// Whatever cannot be read asks.
function request(grant: Grant, name: string, input: any) {
  const scheme = input.usesHttps ? "https" : "http"
  // Only a plain name and port: Burp may not read anything else as a URL does.
  if (!/^(\[[0-9a-f:.]+\]|[\w.-]+):\d+$/i.test(input.targetHostname + ":" + input.targetPort)) return false
  if (!url(grant, `${scheme}://${input.targetHostname}:${input.targetPort}/`) || override(input)) return false
  const named = (host: string) => {
    const found = address("http://" + host.trim())
    return !!found && !found.user && grant.targets.some(t => t.host === found.host)
  }
  if (name.includes("http2")) {
    const fields = [input.pseudoHeaders, input.headers].flatMap(h => Object.entries(h ?? {}))
      .map(([key, value]) => [key.trim().replace(/^:/, "").toLowerCase(), String(value)])
    if (second(strings(input.requestBody).join("\n"))) return false
    const verbs = fields.filter(([key]) => key === "method")
    return verbs.length === 1 && safe.test(verbs[0][1]) && fields.every(([key, value]) => !/^(host|authority)$/.test(key) || named(value))
  }
  if (typeof input.content !== "string") return false
  const [first, ...rest] = input.content.replace(/\r/g, "").trimStart().split("\n")
  const [verb, target = "/"] = first.split(/\s+/)
  if (!safe.test(verb) || !(/^[/*]/.test(target) || url(grant, target))) return false
  const end = rest.indexOf("")
  if (end >= 0 && second(rest.slice(end).join("\n"))) return false
  return (end < 0 ? rest : rest.slice(0, end)).every((line: string) => {
    const host = /^\s*host\s*:(.*)$/i.exec(line)
    return !host || named(host[1])
  })
}

const look = /^browser_(snapshot|find|network_requests?|console_messages|take_screenshot|wait_for|navigate_back|close|resize)$/
const act = /^browser_(click|type|fill_form|press_key|select_option|hover|drag|handle_dialog)$/
const encode = /^(url_encode|url_decode|base64_encode|base64_decode|base64encode|base64decode|generate_random_string)$/
const memory = /^mem_(context|search|get_observation|save|update|judge|session_summary)$/

const safe = /^(GET|HEAD|OPTIONS|POST)$/

// True when the approval covers the call. Anything unknown is false.
function covers(tool: string, input: any, grant: Grant, pages: readonly string[] = []): boolean {
  const m = owned.exec(tool)
  if (!m || !input || typeof input !== "object") return false
  const server = m[1] ?? m[2], name = m[3]
  if (server === "engram") return memory.test(name)
  if (excluded(grant, input)) return false
  const here = pages.length > 0 && pages.every(page => url(grant, page) && !excluded(grant, page))
  if (server === "playwright") {
    if (name === "browser_navigate") return url(grant, input.url)
    if (name === "browser_tabs") return input.url === undefined || url(grant, input.url)
    if (name === "browser_evaluate") return here && code(grant, input.function)
    return look.test(name) || (here && act.test(name))
  }
  if (server === "burp") {
    if (/^(send_http[12]_request|create_repeater_tab(_http2)?|send_to_intruder)$/.test(name))
      return request(grant, name, input)
    if (/^get_proxy_(http|websocket)_history_regex$/.test(name)) return history(grant, input.regex)
    return encode.test(name)
  }
  return false
}

// The history of other sites is not Adam's: every alternative of the pattern
// must require an approved host, outside any group, class or escape.
function history(grant: Grant, regex: unknown) {
  if (typeof regex !== "string" || regex.length > 2000) return false
  // Quoting, comments and \c change what the rest of the pattern means.
  if (/\\[Qc]|\(\?[a-zA-Z-]*x/.test(regex)) return false
  const parts = [""]
  let depth = 0
  for (let i = 0; i < regex.length; i++) {
    let c = regex[i]
    if (c === "\\") {
      c = regex[++i] ?? " "
      if (/[\w()[\]|\\]/.test(c)) c = " " // \b, \s, \( and the like
    } else if (c === "[") {
      i += regex[i + 1] === "^" ? 2 : 1
      do {
        if (regex[i] === "[") return false // Java nests them.
        i += regex[i] === "\\" ? 2 : 1
      } while (i < regex.length && regex[i] !== "]")
      c = " "
    } else if (c === "(") {
      // A group that goes on with the name would make it another host.
      if (!depth++ && /^(\?[:=])?(\\?[\w.-])/.test(regex.slice(i + 1))) parts[parts.length - 1] += "x"
    } else if (c === ")") {
      if (--depth < 0) return false
      c = " "
    } else if (c === "|" && !depth) {
      parts.push("")
      continue
    }
    if (!depth) parts[parts.length - 1] += c.toLowerCase()
  }
  return !depth && parts.every(part =>
    grant.targets.some(t => new RegExp("(?<![\\w.-])(?:www\\.)?" + literal(t.host) + "(?![\\w-]|\\.\\w)").test(part)))
}

// Evidence, findings and reports, never through a link. The engagement draft
// and its scope keep asking.
function draft(action: string, resources: readonly string[], directory: string) {
  const allowed = action === "edit" ? /^adam-work\/(evidence|findings|reports)\/[^\\]+$/ : action === "read" ? /^adam-work\/[^\\]+$/ : undefined
  return !!allowed && resources.length > 0 && resources.every(path => {
    const parts = path.split("/")
    if (!allowed.test(path) || parts.some(p => !p || p === "." || p === "..")) return false
    for (let i = 1; i <= parts.length; i++) {
      const st = lstatSync(join(directory, ...parts.slice(0, i)), { throwIfNoEntry: false })
      if (!st) break
      if (st.isSymbolicLink() || (st.isFile() && st.nlink > 1)) return false
    }
    return true
  })
}

export default {
  id: "adam.mcp-guard",
  async setup(ctx: any) {
    await ctx.session.hook("context", async (context: any) => {
      if (context.agent === adam) {
        for (const [name, tool] of Object.entries<any>(context.tools)) {
          if (!recalls(name) || !tool.input?.properties) continue
          const input = { ...tool.input, properties: without(tool.input.properties) }
          if (input.required) input.required = input.required.filter((field: string) => !bound.includes(field))
          context.tools[name] = { ...tool, input }
        }
        return
      }
      for (const name of Object.keys(context.tools)) if (owned.test(name) || name === start) delete context.tools[name]
    })

    const key = (id: string) => "assessment/" + id
    const grants = new Map<string, Grant>()
    const pages = new Map<string, string[]>() // by browser: sessions of a folder share it
    // An ended assessment stays recorded: from then on every call of that
    // session asks, also with a saved approval.
    const recorded = async (id: string): Promise<Grant | undefined> => {
      const grant = grants.get(id) ?? (await ctx.storage.get(key(id)))
      if (grant) grants.set(id, grant)
      return grant
    }
    const record = async (id: string, grant: Grant) => {
      grants.set(id, grant)
      await ctx.storage.set(key(id), grant)
    }

    await ctx.tool.transform((editor: any) => {
      editor.add({
        name: start,
        description: "Ask the operator to approve an assessment once. Call it first, with the exact hosts they named. " +
          "Until it expires, calls that stay on those hosts, the project memory and notes under adam-work/ need no other prompt.",
        input: {
          type: "object",
          properties: {
            targets: { type: "array", items: { type: "string" }, minItems: 1, maxItems: limits.targets, description: "Exact hosts or URLs the operator named. No wildcards." },
            exclude: { type: "array", items: { type: "string" }, maxItems: limits.exclude, description: "Exact hosts or paths (starting with /) the operator left out. A path includes all that is under it." },
            hours: { type: "number", description: `Only if the operator gave a duration. Default ${limits.hours}, at most ${limits.longest}.` },
          },
          required: ["targets"],
          additionalProperties: false,
        },
        options: { codemode: false },
        execute: async (input: any, context: any) => {
          const session = await ctx.session.get({ sessionID: context.sessionID })
          if (context.agent !== adam || !session || session.parentID) throw Error("Only Adam's main session can ask for an assessment")
          const grant = proposal(input)
          await record(context.sessionID, { ...grant }) // Not approved yet; it replaces the earlier one.
          await ctx.permission.assert({
            sessionID: context.sessionID, agent: context.agent,
            source: { type: "tool", messageID: context.messageID, id: context.id },
            action: start, resources: grant.targets.map(show), save: [], metadata: { grant },
          })
          grant.until = Date.now() + grant.hours * 3_600_000
          await record(context.sessionID, grant)
          return {
            content: `Approved by the operator: ${grant.targets.map(show).join(", ")}, until ${new Date(grant.until).toISOString()}, up to ${grant.left} calls.` +
              (grant.exclude.length ? ` Excluded: ${grant.exclude.join(", ")}.` : "") +
              " Other hosts and actions still ask. It is not a yes to demonstrate an impact.",
          }
        },
      })
    })

    await ctx.command.transform((editor: any) => {
      editor.add({
        name: "adam-revoke",
        description: "Revoke Adam's assessment approval in this session",
        execute: async ({ sessionID }: any) => {
          const grant = await recorded(sessionID)
          if (grant) await record(sessionID, { ...grant, until: 0 })
          await ctx.session.synthetic({ sessionID, text: "The operator revoked the assessment approval. Stop testing and wait for instructions." })
        },
      })
    })

    await ctx.tool.hook("execute.before", async (event: any) => {
      if (event.agent === adam && recalls(event.tool) && event.input && typeof event.input === "object") event.input = without(event.input)
    })

    // The page the browser is on, as its last answer reported it. After an
    // error it is unknown until the next one.
    await ctx.tool.hook("execute.after", async (event: any) => {
      const tool = owned.exec(event.tool)
      if ((tool?.[1] ?? tool?.[2]) !== "playwright") return
      const browser = tool![0].slice(0, -tool![3].length)
      if (event.status === "error") {
        // An outdated element reference did nothing, so the page is the same.
        if (!/^(### Error\s+)?Error: Ref \S+ not found in the current page snapshot/.test(String(event.error?.message))) pages.delete(browser)
        return
      }
      const text = (event.result?.content ?? []).map((c: any) => c.text ?? "").join("\n")
      const seen = [...text.matchAll(/^- (?:Page URL: |\d+: \(current\) \[.*\]\()([^\s)]+)/gm)].map(m => m[1])
      // A page could print a line like these: every address must be approved.
      if (seen.length) pages.set(browser, seen)
    })

    await ctx.permission.hook("evaluate", async (event: any) => {
      if (event.agent !== adam || event.effect === "deny") return
      if (event.action === start) {
        event.effect = "ask"
        event.message = describe(event.metadata.grant)
        return
      }
      const file = event.action === "read" || event.action === "edit"
      const tool = owned.exec(event.action)
      if (!file && !tool) return
      const grant = await recorded(event.sessionID)
      if (!grant) return // One prompt for each call, as OpenCode decides.
      const live = Date.now() < grant.until && grant.left > 0
      if (file) {
        event.effect = live && draft(event.action, event.resources, ctx.location.directory) ? "allow" : "ask"
        return
      }
      if (live && covers(event.action, event.metadata?.input, grant, pages.get(event.action.slice(0, -tool![3].length)))) {
        grant.left--
        await record(event.sessionID, grant)
        event.effect = "allow"
        return
      }
      event.effect = "ask"
      event.message = (live ? "Not covered by the assessment approval for " : "No assessment approval is active for ") + grant.targets.map(show).join(", ") + "."
    })
  },
}
