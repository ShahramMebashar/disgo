// Node sidecar for the cook spike: evaluates the PrettyText bundle in a
// fresh vm context (no Node globals, like MiniRacer) and answers JSON-line
// requests on stdin with JSON-line responses on stdout.
//   {"init": [{"name","source"}...]}            -> {"ok": true} | {"error"}
//   {"id","raw","opts": "<json>","calls": [...]} -> {"id","html"} | {"id","error"}; plus "misses"
import readline from "node:readline";
import vm from "node:vm";

let answers = new Map();
let misses = [];

function canon(v) {
  if (Array.isArray(v)) return v.map(canon);
  if (v && typeof v === "object") {
    const out = {};
    for (const k of Object.keys(v).sort()) out[k] = canon(v[k]);
    return out;
  }
  return v;
}

const key = (method, args) => `${method}(${JSON.stringify(canon(args))})`;

function loadCalls(calls) {
  answers = new Map();
  misses = [];
  for (const c of calls || []) {
    const k = key(c.method, c.args);
    if (!answers.has(k)) answers.set(k, []);
    answers.get(k).push(JSON.stringify(c.result === undefined ? null : c.result));
  }
}

const sandbox = {
  __disgo_log(level, msg) {
    if (level !== "info") process.stderr.write(`node ${level}: ${msg}\n`);
  },
  __disgo_helper(method, argsJSON) {
    const k = key(method, JSON.parse(argsJSON));
    const q = answers.get(k);
    if (!q || q.length === 0) {
      misses.push(k);
      throw new Error(`unrecorded helper call ${k}`);
    }
    return q.length > 1 ? q.shift() : q[0];
  },
};
const ctx = vm.createContext(sandbox);
let cook = null;

function handle(msg) {
  if (msg.init) {
    for (const s of msg.init) vm.runInContext(s.source, ctx, { filename: s.name });
    cook = vm.runInContext("__disgo_cook", ctx);
    return { ok: true };
  }
  loadCalls(msg.calls);
  try {
    return { id: msg.id, html: String(cook(msg.raw, msg.opts)), misses };
  } catch (e) {
    return { id: msg.id, error: String(e && e.stack ? e.stack : e), misses };
  }
}

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
rl.on("line", (line) => {
  let resp;
  try {
    resp = handle(JSON.parse(line));
  } catch (e) {
    resp = { error: String(e && e.stack ? e.stack : e) };
  }
  process.stdout.write(JSON.stringify(resp) + "\n");
});
