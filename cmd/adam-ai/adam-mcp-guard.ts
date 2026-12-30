// Installed by Adam-AI for every folder. It does two things:
//  1. Offers Adam's tools only to adam-orchestrator. Permission rules already
//     deny them to other agents, but a project's own settings can lift those.
//  2. Lets the operator approve an assessment once. adam_start_assessment asks
//     with the exact hosts and limits; until it expires, calls and scanner
//     commands that stay inside need no other prompt. Everything else asks,
//     also with a saved approval.
// It never lifts a denial, and if this file fails OpenCode asks for each call.
// It compares what a call declares. It is not a network filter: a redirect, or
// code that builds an address at run time, can still reach another host.
import { existsSync, lstatSync, mkdirSync, readdirSync, readFileSync, realpathSync, statSync } from "node:fs"
import { join, resolve } from "node:path"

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
const limits = { hours: 4, longest: 8, calls: 500, requests: 100_000, targets: 5, exclude: 20 }

// A port is kept only when it was written, or for a local service.
type Target = { host: string; port?: string }
type Grant = { targets: Target[]; exclude: string[]; hours: number; until: number; left: number; requests?: number }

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
  return { targets, exclude, hours, until: 0, left: limits.calls, requests: limits.requests }
}

const describe = (g: Grant, scanners: string[] = [], paced = scanners.filter(name => programs[name].rate)) =>
  `Approve this assessment once? Targets: ${g.targets.map(show).join(", ")}. A name includes its www. and any port.` +
  (g.exclude.length ? ` Excluded: ${g.exclude.join(", ")}.` : "") +
  ` For ${g.hours} h or ${g.left} calls in this session, without more prompts: browse and act on those hosts with Playwright,` +
  " send them single requests with Burp and read its history for them, use this folder's memory, and write notes under adam-work/." +
  (scanners.length ? ` Also run these scanners against them from your terminal: ${scanners.join(", ")}. Each stops within ${scan.seconds / 60} minutes.` : "") +
  (paced.length ? ` ${paced.join(", ")}: up to ${scan.rate} requests a second for each command, ${limits.requests.toLocaleString("en")} in total.` : "") +
  (scanners.includes("nmap") ? ` nmap: up to ${scan.packets} packets a second for each command.` : "") +
  (scanners.includes("subfinder") ? " subfinder sends the domain to public sources." : "") +
  " Still asks: another host, any other command, password guessing, Interactsh, Burp settings, uploads, and DELETE, PUT or PATCH requests." +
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

// Scanners run in the operator's terminal, through OpenCode's own shell. One
// simple command passes without a prompt when it is a known tool, every option
// is known here, the host is approved and it has a limit. Nothing here runs it.
const share = ["/usr/share", "/opt"]
const scan = { rate: 50, packets: 300, seconds: 1800, threads: 40 }
const apart = ["dos", "intrusive", "default-login", "bruteforce", "fuzz"]

type Scan = { grant: Grant; directory: string; seconds: number; got: Map<string, string>; rest: string[]; lines: string[] }
type Check = (value: string, s: Scan) => boolean
type Tool = {
  flags: Record<string, Check | null> // null: an option without a value
  alias?: Record<string, string>
  short?: RegExp // names that take one dash; the others take two. Without it, either
  attached?: string // one-letter options that may hold their value, as -T3
  files?: true // a value that is also a file here is read from it
  target?: Check // a word that is not an option
  lacks: (s: Scan) => (string | false | undefined)[] // limits for Adam to add
  allows?: (s: Scan) => boolean | string // false or the reason to ask
  rate?: string // the option that sets requests a second
  cost?: (s: Scan) => number // at most, in requests
}

// The words of a command without anything a shell would expand or chain.
function words(command: unknown) {
  if (typeof command !== "string" || command.length > 4000) return
  const text = command.trim(), out: string[] = []
  const word = /[ \t]*((?:[\w@%+:,.\/=-]|'[^'\n]*'|"[^"\\$`!\n]*")+)(?=[ \t]|$)/y
  while (word.lastIndex < text.length) {
    const m = word.exec(text)
    if (!m || m[1].startsWith("=")) return
    out.push(m[1].replace(/'([^']*)'|"([^"]*)"/g, (_, single, double) => single ?? double))
  }
  return out
}

const some: Check = value => !value.includes("FUZZ")
const word: Check = value => /^[\w.,-]+$/.test(value)
const digits: Check = value => /^\d+$/.test(value)
const oneOf = (...values: string[]): Check => value => values.includes(value)
// Nothing before the name or odd after it: tools do not all read a URL alike.
const site: Check = (value, s) => /^https?:\/\/[\w.-]+(?::\d+)?(?:[\/?][^\\]*)?$/i.test(value) && url(s.grant, value) && !excluded(s.grant, [value])
const sites: Check = (value, s) => value.split(",").every(v => site(v, s))
const host: Check = (value, s) => /^[\w.-]+$/.test(value) && s.grant.targets.some(t => t.host === bare(value)) && !s.grant.exclude.includes(bare(value))
const save: Check = (value, s) => value.startsWith("adam-work/evidence/") && draft("edit", [value], s.directory)
const proxy: Check = value => /^(?:(?:http|socks5):\/\/)?(?:127\.0\.0\.1|localhost):\d+\/?$/.test(value)
const header: Check = value => {
  const m = /^([\w-]+) *:/.exec(value)
  return !!m && some(value, undefined as any) && !/^(host|content-length|transfer-encoding|x-http-method|x-http-method-override|x-method-override|x-(?:original|rewrite|forwarded)-(?:url|uri|path|prefix|host))$/i.test(m[1])
}
// Only lists to discover content, never of users or passwords.
const list: Check = (value, s) => {
  try {
    const path = realpathSync(value.replace(/:FUZZ$/, "")), st = statSync(path)
    if (!value.startsWith("/") || !share.some(dir => path.startsWith(dir + "/")) || !st.isFile() || st.size > 50_000_000) return false
    if (!/\/(?:seclists\/discovery|dirb|dirbuster|wfuzz\/wordlist\/general)\//i.test(path) || /\/others\/|user-?(?:enum|name)|passw/i.test(path)) return false
    s.lines = readFileSync(path, "latin1").split("\n").filter(line => line.trim())
    return true
  } catch {
    return false
  }
}

const atMost = (s: Scan, name: string, most: number, how: string, required = true) => {
  const value = s.got.get(name)
  // Zero means no limit to these tools.
  return value === undefined ? required && `add ${how} ${most} or less` : (Number(value) > most || Number(value) < 1) && `use ${how} from 1 to ${most}`
}
const wholePaths = (s: Scan) => !s.grant.exclude.some(x => x.startsWith("/"))
const endings = (s: Scan) => ["", ...(s.got.get("e")?.split(",") ?? [])]
// True when only some ports of this host are approved.
const narrow = (s: Scan, name: string) => !s.grant.targets.some(t => t.host === bare(name) && !t.port && !local(t.host))

// Ruby files, or too many files to tell.
const ruby = (directory: string) => {
  try {
    let seen = 0
    for (const left = [directory]; left.length; ) {
      const at = left.pop()!
      for (const file of readdirSync(at, { withFileTypes: true })) {
        if (++seen > 20_000 || /\.(?:rb|so)$/.test(file.name)) return true
        if (file.isDirectory()) left.push(join(at, file.name))
      }
    }
    return false
  } catch {
    return true
  }
}

const programs: Record<string, Tool> = {
  ffuf: {
    flags: {
      // The name of a parameter is content to discover; its value is a guess.
      u: (value, s) => site(value, s) && value.split("FUZZ").length === 2 && !/(?:=|%(?:25)*3d)[^&]*FUZZ/i.test(value),
      w: list, e: word, X: oneOf("GET", "HEAD", "OPTIONS"), H: header, b: some, o: save, of: oneOf("json", "ejson", "csv", "ecsv", "md", "html"),
      x: proxy, "replay-proxy": proxy, rate: digits, t: digits, p: word, timeout: digits, maxtime: digits, "maxtime-job": digits,
      "recursion-depth": oneOf("1", "2"), mmode: word, fmode: word, mc: some, ml: some, mr: some, ms: some, mt: some, mw: some,
      fc: some, fl: some, fr: some, fs: some, ft: some, fw: some, recursion: null, ac: null, ach: null, ic: null, c: null, s: null, v: null,
      json: null, or: null, sa: null, se: null, sf: null, raw: null, http2: null, "ignore-body": null, noninteractive: null,
    },
    lacks: s => [atMost(s, "rate", scan.rate, "-rate"), atMost(s, "t", scan.threads, "-t", false)],
    allows: s => {
      const address = s.got.get("u")
      if (!address || !s.got.has("w")) return false
      if (wholePaths(s) || !new URL(address).pathname.includes("FUZZ")) return true
      if (s.got.has("recursion")) return false
      const left = s.grant.exclude.filter(x => x.startsWith("/")).map(x => new RegExp("^" + literal(plain(x)) + "(?![\\w-])"))
      return !s.lines.some(line => endings(s).some(end => {
        const path = resolved(plain(address.replace("FUZZ", line + end).replace(/^\w+:\/\/[^/]*/, "")))
        return left.some(x => x.test(path))
      }))
    },
    rate: "rate",
    cost: s => (s.got.has("recursion") ? Infinity : s.lines.length * endings(s).length),
  },
  feroxbuster: {
    flags: {
      u: site, w: list, x: word, t: digits, d: oneOf("1", "2", "3"), L: digits, "rate-limit": digits, m: oneOf("GET", "HEAD"), H: header, b: some, a: some,
      p: proxy, P: proxy, o: save, T: digits, C: word, S: word, W: word, N: word, X: some, s: word, "time-limit": word,
      n: null, k: null, q: null, silent: null, json: null, A: null, e: null, E: null, B: null, "no-state": null, "dont-extract-links": null, "auto-tune": null, "auto-bail": null,
    },
    alias: {
      url: "u", wordlist: "w", extensions: "x", threads: "t", depth: "d", "scan-limit": "L", methods: "m", headers: "H", cookies: "b", "user-agent": "a", proxy: "p",
      "replay-proxy": "P", output: "o", timeout: "T", "filter-status": "C", "filter-size": "S", "filter-words": "W", "filter-lines": "N", "filter-regex": "X",
      "status-codes": "s", "no-recursion": "n", insecure: "k", quiet: "q", "random-agent": "A", "extract-links": "e", "collect-extensions": "E", "collect-backups": "B",
    },
    short: /^.$/,
    // Its rate is for each directory, so only one at a time.
    lacks: s => [atMost(s, "rate-limit", scan.rate, "--rate-limit"), atMost(s, "t", scan.threads, "-t", false), s.got.get("L") !== "1" && "add -L 1", !s.got.has("no-state") && "add --no-state"],
    allows: s => s.got.has("u") && s.got.has("w") && wholePaths(s) && !existsSync(join(s.directory, "ferox-config.toml")),
    rate: "rate-limit",
  },
  nuclei: {
    flags: {
      u: (value, s) => !value.includes(",") && site(value, s), // it splits a list of targets
      tags: word, etags: word, id: word, eid: word, s: word, es: word, pt: word, rl: digits, c: digits, bs: digits, timeout: digits, retries: digits, mhe: digits,
      H: header, p: proxy, o: save, as: null, ni: null, duc: null, silent: null, nc: null, j: null, or: null, ot: null, nm: null, ts: null, stats: null, dr: null, fhr: null, ldp: null,
    },
    alias: {
      target: "u", "exclude-tags": "etags", "template-id": "id", "exclude-id": "eid", severity: "s", "exclude-severity": "es", type: "pt", "rate-limit": "rl", concurrency: "c", "bulk-size": "bs",
      "max-host-error": "mhe", header: "H", proxy: "p", output: "o", "automatic-scan": "as", "no-interactsh": "ni", "disable-update-check": "duc", "no-color": "nc", jsonl: "j",
      "omit-raw": "or", "omit-template": "ot", "no-meta": "nm", timestamp: "ts", "disable-redirects": "dr", "follow-host-redirects": "fhr", "leave-default-ports": "ldp",
    },
    lacks: s => {
      const left = (s.got.get("etags") ?? "").split(",")
      return [atMost(s, "rl", scan.rate, "-rl"), !s.got.has("ni") && "add -ni", !s.got.has("fhr") && !s.got.has("dr") && "add -fhr",
        // Its network templates choose their own port.
        s.got.has("u") && narrow(s, new URL(s.got.get("u")!).hostname) && s.got.get("pt") !== "http" && "add -pt http", !apart.every(tag => left.includes(tag)) && "add -etags " + apart.join(",")]
    },
    files: true,
    allows: s => s.got.has("u") && wholePaths(s),
    rate: "rl",
  },
  "httpx-toolkit": {
    flags: {
      // A path that is also a local file would send its lines to the target.
      u: sites, path: value => [value, ...value.split(",")].every(v => /^\/[\w.,%\/-]*$/.test(v) && !(v.length > 1 && existsSync(v))),
      rl: digits, t: digits, timeout: digits, retries: digits, H: header, proxy, o: save, hash: word, sc: null, cl: null, ct: null, location: null, favicon: null, rt: null, lc: null, wc: null,
      title: null, server: null, td: null, method: null, ws: null, ip: null, cname: null, cdn: null, probe: null, j: null, irh: null, silent: null, nc: null, fhr: null, duc: null, "no-stdin": null, http2: null, "tls-grab": null,
    },
    alias: {
      target: "u", "rate-limit": "rl", threads: "t", header: "H", "http-proxy": "proxy", output: "o", "status-code": "sc", "content-length": "cl", "content-type": "ct", "response-time": "rt", "line-count": "lc",
      "word-count": "wc", "web-server": "server", "tech-detect": "td", websocket: "ws", json: "j", "include-response-header": "irh", "no-color": "nc", "follow-host-redirects": "fhr", "disable-update-check": "duc",
    },
    lacks: s => [atMost(s, "rl", scan.rate, "-rl"), atMost(s, "t", scan.threads, "-t", false)],
    files: true,
    // It joins each address with each path.
    allows: s => s.got.has("u") && !(s.got.get("path") ?? "").split(",").some(path =>
      excluded(s.grant, [path, ...s.got.get("u")!.split(",").map(u => u.replace(/[?#].*$/, "").replace(/\/+$/, "") + path)])),
    rate: "rl",
    cost: s => s.got.get("u")!.split(",").length * (s.got.get("path") ?? "").split(",").length,
  },
  subfinder: {
    flags: { d: (value, s) => value.split(",").every(v => host(v, s)), s: word, es: word, rl: digits, t: digits, timeout: digits, "max-time": digits, o: save, all: null, recursive: null, silent: null, nc: null, oJ: null, cs: null, nW: null, oI: null, v: null, duc: null },
    alias: { domain: "d", sources: "s", "exclude-sources": "es", "rate-limit": "rl", output: "o", "no-color": "nc", json: "oJ", "collect-sources": "cs", active: "nW", ip: "oI", "disable-update-check": "duc" },
    files: true,
    lacks: () => [],
    allows: s => s.got.has("d"),
  },
  whatweb: {
    flags: {
      a: oneOf("1", "3"), "follow-redirect": word, "max-redirects": digits, U: some, H: header, c: some, proxy, color: word, t: digits, "open-timeout": digits, "read-timeout": digits, wait: digits,
      "log-brief": save, "log-json": save, "log-verbose": save, q: null, v: null, "no-errors": null, "no-cookies": null,
    },
    alias: { aggression: "a", "user-agent": "U", header: "H", cookie: "c", colour: "color", "max-threads": "t", quiet: "q", verbose: "v" },
    short: /^.$/,
    attached: "a",
    target: site,
    lacks: s => [!/^(never|same-site)$/.test(s.got.get("follow-redirect") ?? "") && "use --follow-redirect=same-site", atMost(s, "t", scan.threads, "-t", false)],
    // Level 3 chooses more paths, and Ruby looks for its files here too.
    allows: s => s.rest.length > 0 && (s.got.get("a") !== "3" || wholePaths(s)) && (!ruby(s.directory) || "whatweb would load the Ruby files of this folder"),
  },
  testssl: {
    flags: {
      warnings: oneOf("batch", "off"), color: digits, severity: word, "connect-timeout": digits, "openssl-timeout": digits, mapping: word, n: word, proxy, jsonfile: save, "jsonfile-pretty": save, csvfile: save, logfile: save, htmlfile: save,
      ...Object.fromEntries("p P S s f h c g U H I T R C B O Z W F D J A L e E q wide sneaky ids-friendly show-each disable-rating assume-http ssl-native append overwrite BB".split(" ").map(name => [name, null])),
    },
    alias: { protocols: "p", "server-preference": "P", "server-defaults": "S", std: "s", fs: "f", headers: "h", "client-simulation": "c", grease: "g", vulnerable: "U", heartbleed: "H", quiet: "q", nodns: "n", oj: "jsonfile", oJ: "jsonfile-pretty", oC: "csvfile", oL: "logfile", oH: "htmlfile" },
    short: /^(?:.|o[jJCLH])$/,
    target: (value, s) => site(/^https:\/\//.test(value) ? value : "https://" + value, s),
    lacks: s => [!s.got.has("warnings") && "add --warnings batch"],
    allows: s => s.rest.length === 1,
  },
  nmap: {
    flags: {
      p: value => /^(?:-|\d{1,5}(?:-\d{1,5})?(?:,\d{1,5}(?:-\d{1,5})?)*)$/.test(value), T: oneOf("0", "1", "2", "3", "4"), "top-ports": digits, "max-rate": digits, "max-retries": digits, "host-timeout": word, "version-intensity": digits,
      script: value => value.split(",").every(v => /^(?:default|banner|http-(?:title|headers|methods|robots\.txt|server-header)|ssl-(?:cert|enum-ciphers))$/.test(v)),
      oN: save, oX: save, oG: save, oA: (value, s) => ["nmap", "xml", "gnmap"].every(end => save(value + "." + end, s)), sT: null, sS: null, sV: null, sC: null, sCV: null, Pn: null, n: null, F: null, open: null, reason: null, v: null, vv: null, "version-light": null,
    },
    short: /^(?:.|s[TSVC]|sCV|Pn|vv|o[NXGA])$/,
    attached: "pT",
    target: host,
    lacks: s => [atMost(s, "max-rate", scan.packets, "--max-rate")],
    // A name covers any port; an address, only the ports approved with it.
    allows: s => s.rest.length > 0 && (wholePaths(s) || !["sC", "sCV", "script"].some(name => s.got.has(name))) && s.rest.every(name => {
      const ports = s.grant.targets.filter(t => t.host === bare(name)).flatMap(t => (t.port ? [t.port] : ["80", "443"]))
      return !narrow(s, name) || (s.got.get("p") ?? "none").split(",").every(p => ports.includes(p))
    }),
  },
}
programs["testssl.sh"] = programs.testssl

// What becomes of a command: it runs within the approval at a cost in requests,
// Adam has to fix it first, or the operator is asked.
function scanner(input: any, grant: Grant, directory: string): { cost: number; rate: number; seconds: number } | { fix: string } | { ask: string } {
  const all = words(input?.command)
  if (!all?.length) return { ask: "only one simple command runs without asking" }
  if (input.workdir !== undefined && input.workdir !== directory) return { ask: "it runs in another directory" }
  let seconds = 0
  if (all[0] === "timeout") {
    all.shift()
    if (all[0] === "-k") all.splice(0, 2)
    const m = /^(\d+)([sm]?)$/.exec(all.shift() ?? "")
    if (!m) return { ask: "its time limit cannot be read" }
    seconds = Number(m[1]) * (m[2] === "m" ? 60 : 1)
  }
  const name = all.shift() ?? "", tool = Object.hasOwn(programs, name) ? programs[name] : undefined
  if (!tool) return { ask: `${name || "it"} is not one of Adam's scanners` }
  const s: Scan = { grant, directory, seconds, got: new Map(), rest: [], lines: [] }
  // What Adam can put right without the operator: a missing scheme or folder.
  const better = (value: string, check: Check, address: boolean) => {
    const full = ["http://", "https://"].map(scheme => value.split(",").map(v => (/^\w+:\/\//.test(v) ? v : scheme + v)).join(","))
    if (address && full[0] !== value && full.every(v => check(v, s))) return { fix: `Write the target of ${name} as ${full.join(" or ")}.` }
    if (/^[\w-][\w.-]*$/.test(value) && check("adam-work/evidence/" + value, s)) return { fix: `Save the output of ${name} as adam-work/evidence/${value}.` }
    const only = /^https?:\/\/([\w.-]+)\/?$/.exec(value)
    if (only && check(only[1], s)) return { fix: `Give ${name} only the name: ${only[1]}.` }
  }
  while (all.length) {
    const next = all.shift()!
    if (!next.startsWith("-")) {
      if (!tool.target?.(next, s)) return (tool.target && better(next, tool.target, true)) || { ask: `${next} is not an approved target of ${name}` }
      s.rest.push(next)
      continue
    }
    let m = /^--?([A-Za-z][\w-]*)(?:=([^]*))?$/.exec(next)
    if (m && tool.short && tool.short.test(m[1]) === next.startsWith("--")) m = null
    if (tool.attached && !(m && Object.hasOwn(tool.flags, m[1]))) m = new RegExp(`^-([${tool.attached}])([^]+)$`).exec(next) ?? m
    const flag = m && (tool.alias && Object.hasOwn(tool.alias, m[1]) ? tool.alias[m[1]] : m[1])
    if (!m || !flag || !Object.hasOwn(tool.flags, flag)) return { ask: `${name} ${next} is not an option Adam uses alone` }
    const check = tool.flags[flag]
    if (check && s.got.has(flag) && flag !== "H") return { ask: `${name} -${flag} appears twice` }
    if (!check) {
      if (m[2] !== undefined) return { ask: `${name} ${next} cannot be read` }
      s.got.set(flag, "")
      continue
    }
    const value = m[2] ?? all.shift()
    if (value === undefined || !check(value, s)) return (value !== undefined && better(value, check, flag === "u")) || { ask: `${name} ${next} ${m[2] === undefined ? value ?? "" : ""} is outside the approval`.replace(/ +/g, " ") }
    if (tool.files && check !== save && [value, ...value.split(",")].some(v => v && existsSync(resolve(directory, v)))) return { ask: `${name} would read ${next} from a file of this folder` }
    s.got.set(flag, value)
  }
  const allowed = tool.allows?.(s) ?? true
  if (allowed !== true) return { ask: allowed || `${name} would reach something that was not approved` }
  const lacks = [
    (!seconds || seconds > scan.seconds) && `start it with \`timeout SECONDS\`, ${scan.seconds} or less`, ...tool.lacks(s),
  ].filter(Boolean)
  if (lacks.length) return { fix: `To run ${name} within the approval, ${lacks.join("; ")}.` }
  const rate = tool.rate ? Number(s.got.get(tool.rate)) : 0
  return { cost: Math.min(rate * seconds, tool.cost?.(s) ?? Infinity), rate, seconds }
}

const installed = () => {
  const dirs = (process.env.PATH ?? "").split(":").filter(dir => dir.startsWith("/"))
  return Object.keys(programs).filter(name => dirs.some(dir => existsSync(join(dir, name))))
}
const lists = () =>
  ["seclists/Discovery/Web-Content/common.txt", "seclists/Discovery/Web-Content/raft-medium-directories.txt", "seclists/Discovery/Web-Content/raft-medium-files.txt",
    "seclists/Discovery/Web-Content/api/api-endpoints.txt", "seclists/Discovery/Web-Content/burp-parameter-names.txt", "wordlists/dirb/common.txt", "wordlists/dirbuster/directory-list-2.3-medium.txt"]
    .flatMap(path => share.map(dir => join(dir, path))).filter(path => existsSync(path))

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
    const live = (grant: Grant) => Date.now() < grant.until && grant.left > 0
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
              ` Scanners installed: ${installed().join(", ") || "none"}. Word lists: ${lists().join(", ") || "none"}.` +
              " Other hosts, commands and actions still ask. It is not a yes to demonstrate an impact.",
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

    // The permission of a shell call does not say what was typed, so it is read
    // before. A missing limit goes back to Adam instead of to the operator.
    const commands = new Map<string, { text: string; verdict: ReturnType<typeof scanner>; started?: number; until?: number }>()
    const typed = (event: any, id: unknown) => event.sessionID + " " + id
    await ctx.tool.hook("execute.before", async (event: any) => {
      if (event.agent === adam && event.tool === "shell") {
        const grant = await recorded(event.sessionID)
        if (!grant || !live(grant)) return
        const verdict = scanner(event.input, grant, ctx.location.directory)
        if ("fix" in verdict) throw Error(verdict.fix)
        const left = Math.floor((grant.until - Date.now()) / 1000)
        if ("cost" in verdict && verdict.seconds > left) throw Error(`The approval ends in ${left} seconds: use a shorter timeout, or ask for a new assessment.`)
        commands.set(typed(event, event.id), { text: String(event.input?.command).trim(), verdict })
        return
      }
      if (event.agent === adam && recalls(event.tool) && event.input && typeof event.input === "object") event.input = without(event.input)
    })

    // The page the browser is on, as its last answer reported it. After an
    // error it is unknown until the next one.
    await ctx.tool.hook("execute.after", async (event: any) => {
      const command = commands.get(typed(event, event.id))
      if (command) {
        commands.delete(typed(event, event.id))
        const { started, until, verdict } = command
        const grant = started && "cost" in verdict && event.result?.metadata?.status !== "running" && (await recorded(event.sessionID))
        if (grant && grant.until === until) {
          // It ended before its limit: the requests it could not send come back.
          const used = Math.ceil(((Date.now() - started) / 1000) * verdict.rate)
          grant.requests = Math.min(limits.requests, (grant.requests ?? 0) + Math.max(0, verdict.cost - used))
          await record(event.sessionID, grant)
        }
      }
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
        event.message = describe(event.metadata.grant, installed())
        return
      }
      const file = event.action === "read" || event.action === "edit"
      const tool = owned.exec(event.action)
      if (!file && !tool && event.action !== "shell") return
      const grant = await recorded(event.sessionID)
      if (!grant) {
        // One prompt for each call, as OpenCode decides. Allow always on a command
        // that starts with timeout would open the terminal, so it does not count.
        if (event.action === "shell" && event.effect === "allow") event.effect = "ask"
        return
      }
      const now = live(grant)
      if (event.action === "shell") {
        const command = commands.get(typed(event, event.source?.id)), verdict = command?.verdict
        const covered = now && verdict && "cost" in verdict && event.resources.length === 1 && event.resources[0] === command!.text
        // An approval of an earlier release has no requests: it did not name the scanners.
        let place = true
        try {
          if (covered) mkdirSync(join(ctx.location.directory, "adam-work/evidence"), { recursive: true, mode: 0o700 })
        } catch {
          place = false
        }
        if (covered && place && grant.requests !== undefined && verdict.cost <= grant.requests) {
          grant.left--
          grant.requests -= verdict.cost
          command!.started = Date.now()
          command!.until = grant.until
          await record(event.sessionID, grant)
          event.effect = "allow"
          return
        }
        event.effect = "ask"
        event.message = now
          ? "Not covered by the assessment approval: " + (!place ? "adam-work/evidence cannot be created" : covered ? (grant.requests === undefined ? "it was given before Adam had scanners" : "it could use more requests than are left") : verdict && "ask" in verdict ? verdict.ask : "it could not be read") + "."
          : "No assessment approval is active."
        return
      }
      if (file) {
        event.effect = now && draft(event.action, event.resources, ctx.location.directory) ? "allow" : "ask"
        return
      }
      if (now && covers(event.action, event.metadata?.input, grant, pages.get(event.action.slice(0, -tool![3].length)))) {
        grant.left--
        await record(event.sessionID, grant)
        event.effect = "allow"
        return
      }
      event.effect = "ask"
      event.message = (now ? "Not covered by the assessment approval for " : "No assessment approval is active for ") + grant.targets.map(show).join(", ") + "."
    })
  },
}
