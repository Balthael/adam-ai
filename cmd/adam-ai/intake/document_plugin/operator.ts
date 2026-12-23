import { spawn, spawnSync } from "node:child_process"
import { createHash, createHmac, timingSafeEqual } from "node:crypto"
import { closeSync, constants, fstatSync, lstatSync, openSync, readSync, realpathSync } from "node:fs"
import { dirname, isAbsolute, join, resolve } from "node:path"
import { fileURLToPath } from "node:url"

export const agent = "adam-orchestrator"
export const tool = "adam_propose_document"
export const directory = resolve(fileURLToPath(new URL("../../../", import.meta.url)))
export const sha256 = /^[0-9a-f]{64}$/
export const receiptID = /^[0-9a-f]{32}$/
const uid = process.geteuid?.()

export function emptyProposalInput(input: unknown): boolean {
  return !!input && typeof input === "object" && !Array.isArray(input) && Object.keys(input).length === 0
}

function absolute(path: unknown): path is string {
  return typeof path === "string" && path !== "/" && path.length <= 4096 &&
    isAbsolute(path) && resolve(path) === path && !/[\x00-\x1f\x7f]/.test(path)
}

const within = (path: string, root: string) => path === root || path.startsWith(root + "/")

function privateFile(path: string) {
  if (process.platform !== "linux" || uid === undefined || !absolute(path) || realpathSync(path) !== path)
    throw Error("Unverified local path")
  for (let at = dirname(path); ; at = dirname(at)) {
    const info = lstatSync(at)
    const scratch = (at === "/tmp" || at === "/var/tmp") && info.uid === 0 && (info.mode & 0o1000)
    if (!info.isDirectory() || (info.uid !== uid && info.uid !== 0) || ((info.mode & 0o022) && !scratch))
      throw Error("Untrusted local directory")
    if (at === "/") break
  }
  return openSync(path, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK)
}

type Binding = {
  Workspace: string; Home: string; Data: string; State: string;
  Executable: string; SHA256: string; Key: string; Device: string; Inode: string;
}

function readRecord(path: string, limit: number) {
  const fd = privateFile(path)
  try {
    const st = fstatSync(fd, { bigint: true })
    if (!st.isFile() || st.nlink !== 1n || st.uid !== BigInt(uid!) || (st.mode & 0o777n) !== 0o600n ||
        st.size < 1n || st.size > BigInt(limit)) throw Error("Non-private installation record")
    const bytes = Buffer.alloc(Number(st.size))
    const size = readSync(fd, bytes, 0, bytes.length, 0)
    if (size !== bytes.length || fstatSync(fd, { bigint: true }).ctimeNs !== st.ctimeNs)
      throw Error("Installation record changed")
    return { data: JSON.parse(bytes.toString("utf8")), hash: createHash("sha256").update(bytes).digest("hex") }
  } finally {
    closeSync(fd)
  }
}

export function binding(): Binding {
  const home = process.env.HOME
  if (!absolute(home)) throw Error("No local HOME")
  const state = process.env.XDG_STATE_HOME || join(home, ".local", "state")
  const data = process.env.XDG_DATA_HOME || join(home, ".local", "share")
  if (!absolute(state) || !absolute(data) || within(home, directory) ||
      [state, data].some(path => within(path, directory) || within(directory, path))) throw Error("Invalid local storage")
  const key = createHash("sha256").update(directory).digest("hex")
  const parent = join(state, "adam-ai", "projects", key)
  for (const dir of [parent, dirname(parent), dirname(dirname(parent))]) {
    const st = lstatSync(dir)
    if (!st.isDirectory() || st.uid !== uid || (st.mode & 0o777) !== 0o700) throw Error("Non-private installation")
  }
  const path = join(parent, "document-operator.json")
  const { data: d, hash } = readRecord(path, 8192)
  const { data: receipt } = readRecord(join(parent, "adam-document-binding.json"), 65536)
  if (receipt.Host !== "OpenCode" || receipt.Component !== "adam-document-binding" ||
      receipt.Workspace !== directory || receipt.Path !== path || receipt.Version !== "1.0" ||
      receipt.Prior !== "absent" || receipt.Verification !== "SHA-256 verified" ||
      receipt.Hash !== hash || receipt.File?.Hash !== hash ||
      !absolute(d.Executable) || within(d.Executable, directory) ||
      d.Workspace !== directory || d.Home !== home || d.State !== state || d.Data !== data ||
      typeof d.Device !== "string" || !/^\d{1,20}$/.test(d.Device) || typeof d.Inode !== "string" || !/^\d{1,20}$/.test(d.Inode) ||
      typeof d.SHA256 !== "string" || !sha256.test(d.SHA256) || typeof d.Key !== "string" || !sha256.test(d.Key))
    throw Error("Binding does not match the local installation")
  return d
}

function signature(d: Binding, session: string, message: string, call: string, issued: number) {
  return createHmac("sha256", Buffer.from(d.Key, "hex"))
    .update(JSON.stringify([tool, d.Workspace, session, message, call, issued])).digest("hex")
}

export function proposalProof(d: Binding, session: string, message: string, call: string) {
  const issued = Date.now()
  return { issued, mac: signature(d, session, message, call, issued) }
}

export function proofTime(value: unknown, session: string, message: string, call: string) {
  if (!value || typeof value !== "object" || !("issued" in value) || !("mac" in value) ||
      typeof value.issued !== "number" || !Number.isSafeInteger(value.issued) ||
      typeof value.mac !== "string" || !sha256.test(value.mac)) return
  const expected = signature(binding(), session, message, call, value.issued)
  if (timingSafeEqual(Buffer.from(value.mac, "hex"), Buffer.from(expected, "hex"))) return value.issued
}

type Receipt = { ProjectKey: string; EngagementID: string; EvidenceID: string; SHA256: string; Size: number }
export type Summary = { ID: string; Name: string; Client: string; Status: string }
export type WorkFile = { Path: string; Size: number; Safe: boolean }
export type WorkRecord = Receipt & { ImportedAt: string; Kind: string; Name: string; Integrity: string }
type Reply = {
  status: string; receipt?: Receipt; review?: Receipt & { Document: string; ExpiresAt: string }; integrity?: string
  references?: "confirmed" | "unconfirmed"; matches?: Receipt[]
  // Engagement work verbs; values come from the local helper, never the model.
  detail?: string; engagements?: Summary[]; files?: WorkFile[]; truncated?: boolean; records?: WorkRecord[]
  registration?: { Engagement: { ID: string; Name: string; Client: string; Objectives: string; Reference: string;
    Window: { Start: string; End: string }; Rules: { Allowed: string[]; Prohibited: string[] };
    Scope: { Version: string; Include: { Value: string }[]; Exclude: { Value: string }[] } }; SHA256: string; ExpiresAt: string }
  engagement?: Summary; record?: WorkRecord; directory?: string
  archive?: { EngagementID: string; Kind: string; Path: string; ProjectKey: string; EvidenceID: string;
    SHA256: string; Size: number; ExpiresAt: string }
  resume?: { EngagementID: string; Directory: string; Records: WorkRecord[]; Copies: number; ExpiresAt: string }
}

function measuredHelper(d: Binding) {
  const fd = privateFile(d.Executable)
  try {
    const before = fstatSync(fd, { bigint: true })
    if (!before.isFile() || (before.uid !== BigInt(uid!) && before.uid !== 0n) ||
        String(before.dev) !== d.Device || String(before.ino) !== d.Inode ||
        before.nlink !== 1n || before.size < 1n || before.size > (128n << 20n) ||
        (before.mode & 0o6022n) || !(before.mode & 0o111n)) throw Error("Untrusted helper")
    const hash = createHash("sha256")
    const bytes = Buffer.alloc(65536)
    for (let pos = 0; pos < Number(before.size);) {
      const size = readSync(fd, bytes, 0, Math.min(bytes.length, Number(before.size) - pos), pos)
      if (size === 0) throw Error("Helper changed")
      hash.update(bytes.subarray(0, size))
      pos += size
    }
    const after = fstatSync(fd, { bigint: true })
    if (before.ctimeNs !== after.ctimeNs || hash.digest("hex") !== d.SHA256) throw Error("Helper changed")
    return fd
  } catch (error) {
    closeSync(fd)
    throw error
  }
}

export function startHelper(d: Binding) {
  const fd = measuredHelper(d)
  const child = (() => {
    try {
      return spawn(`/proc/${process.pid}/fd/${fd}`, ["--document-helper"], {
        cwd: d.Workspace, shell: false, stdio: ["pipe", "pipe", "ignore"],
        env: { HOME: d.Home, XDG_STATE_HOME: d.State, XDG_DATA_HOME: d.Data },
      })
    } catch (error) {
      closeSync(fd)
      throw error
    }
  })()
  let received = 0
  let buffer = ""
  let waiter: (() => void) | undefined
  let ended = false
  let failed = false
  const stop = (error: boolean) => {
    failed ||= error
    ended = true
    waiter?.()
  }
  child.on("error", () => stop(true))
  child.once("close", () => closeSync(fd))
  child.stdin.on("error", () => stop(true))
  child.stdout.on("error", () => stop(true))
  child.stdout.on("end", () => stop(false))
  child.stdout.on("data", (chunk: Buffer) => {
    received += chunk.length
    if (received > 262144) { // Bounded: up to 256 verified records per reply.
      child.kill()
      stop(true)
      return
    }
    buffer += chunk.toString("utf8")
    waiter?.()
  })
  let closed = false
  return {
    async send(request: string): Promise<Reply> {
      child.stdin.write(request + "\n")
      while (!failed && !ended && !buffer.includes("\n")) {
        await new Promise<void>(resolve => { waiter = resolve })
        waiter = undefined
      }
      const end = buffer.indexOf("\n")
      if (failed || end < 0) throw Error("Local helper unavailable")
      const result = JSON.parse(buffer.slice(0, end))
      buffer = buffer.slice(end + 1)
      return result
    },
    close() {
      if (closed) return
      closed = true
      child.stdin.end() // EOF cancels an outstanding plan without publishing.
      stop(true)
      const timer = setTimeout(() => child.kill("SIGKILL"), 500)
      child.once("close", () => clearTimeout(timer))
    },
  }
}

export const evidenceLabel = /^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$/
export function responseSlot(d: Binding) {
  const key = createHash("sha256").update(d.Workspace).digest("hex")
  return join(d.State, "adam-ai", "projects", key, "selected-response.http")
}

// The raw response is an inherited fd, never a JS string, tool result or argument.
export function projectCookie(id: string, name: string) {
  if (!evidenceLabel.test(id) || !evidenceLabel.test(name)) throw Error("Invalid evidence label")
  const d = binding()
  const input = privateFile(responseSlot(d))
  try {
    const before = fstatSync(input, { bigint: true })
    if (!before.isFile() || before.nlink !== 1n || before.uid !== BigInt(uid!) ||
        (before.mode & 0o022n) || before.size < 1n) throw Error("Invalid response export")
    const exe = measuredHelper(d)
    try {
      const r = spawnSync(`/proc/${process.pid}/fd/${exe}`, ["--burp-cookie-evidence", id, name], {
        cwd: d.Workspace, env: {}, stdio: [input, "pipe", "ignore"], encoding: "utf8", timeout: 2000, maxBuffer: 1024,
      })
      const prefix = `${id}: Set-Cookie: ${name}=[redacted]`
      const line = r.stdout?.replace(/\n$/, "")
      if (r.status !== 0 || !line?.startsWith(prefix) || before.ctimeNs !== fstatSync(input, { bigint: true }).ctimeNs ||
          !/^(?:; (?:Secure|HttpOnly|Partitioned|(?:Path|Domain|SameSite|Max-Age|Expires|Priority)=\[redacted\]))*$/i
            .test(line.slice(prefix.length)) || /[\r\n]/.test(line)) throw Error("No safe projection")
      return line
    } finally {
      closeSync(exe)
    }
  } finally {
    closeSync(input)
  }
}
