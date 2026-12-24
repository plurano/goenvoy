#!/usr/bin/env node
// Check that every relative link and image in tracked Markdown leads to a tracked file or folder.
// micromark renders CommonMark with GitHub tables and footnotes; parse5 reads the tags of the result, so raw HTML counts too.
// Both parsers come from the lock file of the Markdown gate, tools/markdownlint/package-lock.json.
// Read: href, src, srcset and poster of every tag. Not checked: anchors, web addresses, a link definition or footnote that no
// text uses, and where a tracked symlink leads. script, style and textarea count as text, because GitHub shows these tags as text.
// usage: node tools/doc-links.mjs [repository]
import { execFileSync, spawnSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { cpSync, mkdtempSync, readFileSync, realpathSync, rmSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const SELF = fileURLToPath(import.meta.url);
const LOCK_DIR = path.join(path.dirname(SELF), "markdownlint");
const INSTALL_TIMEOUT_MS = 300_000;
const SCAN_TIMEOUT_MS = 120_000;
const GIT_TIMEOUT_MS = 30_000;
const MAX_GIT_BYTES = 64 * 1024 * 1024;
const MAX_FILE_BYTES = 1024 * 1024;
const MAX_PRINTED = 100;
const SYMLINK = "120000";
const SUBMODULE = "160000";
const TARGET_ATTRIBUTES = new Set(["href", "src", "poster", "xlink:href"]);
// Why: an allow list, so a mistyped scheme or a file: address fails instead of passing as a web address.
const OUTSIDE_SCHEMES = new Set(["http:", "https:", "mailto:", "data:"]);
// Why: a random folder shows a link that leaves the repository, even one that comes back by name.
const ORIGIN = "https://repository.invalid";
const TOP = `/${randomUUID()}/`;

/** Known broken links: one file, its exact targets and the last day on which they are accepted. */
export const EXCEPTIONS = Object.freeze([
  {
    file: "tools/figures/third_party/interfig/VENDOR.md",
    targets: [
      "../../../../docs/guides/figures.md",
      "../../../../docs/adr/0015-interactive-figures-from-vendored-interfig.md",
    ],
    // Why: Praetor renders this file and its links lead to Praetor's own docs. MEL category D, 120 days from 2026-12-24.
    until: "2027-04-23",
  },
]);

/** Run Git in a folder and return its output. */
function git(folder, ...args) {
  // Why: a Git hook exports GIT_DIR and GIT_INDEX_FILE, which would point Git at another tree than the given folder.
  const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !name.startsWith("GIT_")));
  return execFileSync("git", ["-C", folder, ...args], { env, encoding: "utf8", maxBuffer: MAX_GIT_BYTES, timeout: GIT_TIMEOUT_MS });
}

/** Install the locked parsers into an empty folder. */
export function installParsers(folder) {
  for (const name of ["package.json", "package-lock.json"]) {
    cpSync(path.join(LOCK_DIR, name), path.join(folder, name));
  }
  execFileSync("npm", ["ci", "--ignore-scripts", "--no-audit", "--no-fund", "--prefer-offline"], {
    cwd: folder,
    stdio: ["ignore", "ignore", "inherit"],
    timeout: INSTALL_TIMEOUT_MS,
  });
}

/** Load the parsers from a folder that installParsers filled. */
export function loadParsers(folder) {
  const load = createRequire(path.join(folder, "package.json"));
  const { gfmTable, gfmTableHtml } = load("micromark-extension-gfm-table");
  const { gfmFootnote, gfmFootnoteHtml } = load("micromark-extension-gfm-footnote");
  const { micromark } = load("micromark");
  const { Tokenizer } = load("parse5");
  const options = {
    allowDangerousHtml: true,
    allowDangerousProtocol: true,
    extensions: [gfmTable(), gfmFootnote()],
    htmlExtensions: [gfmTableHtml(), gfmFootnoteHtml()],
  };
  return { render: (text) => micromark(text, options), Tokenizer };
}

/** Return the addresses of a srcset value, split as the HTML standard splits them. */
export function srcsetTargets(value) {
  const targets = [];
  const address = /[\s,]*(\S+)/uy;
  const descriptors = /(?:\([^)]*\)?|[^,(])*/uy;
  for (let match = address.exec(value); match !== null; match = address.exec(value)) {
    const target = match[1].replace(/,+$/u, "");
    if (target !== "") {
      targets.push(target);
    }
    // Why: an address that ends with a comma has no descriptor; otherwise the next comma outside brackets ends the entry.
    if (target === match[1]) {
      descriptors.lastIndex = address.lastIndex;
      descriptors.exec(value);
      address.lastIndex = descriptors.lastIndex;
    }
  }
  return targets;
}

/** Return every link target of a Markdown text, in the order of the rendered page. */
export function linkTargets(text, parsers) {
  const targets = [];
  const ignore = () => {};
  // Why: only the tokenizer runs. A tree builder drops links inside select, title or frameset elements, which GitHub shows.
  const tokenizer = new parsers.Tokenizer({}, {
    onStartTag(tag) {
      for (const { name, value } of tag.attrs) {
        if (name === "srcset") {
          targets.push(...srcsetTargets(value));
        } else if (TARGET_ATTRIBUTES.has(name)) {
          targets.push(value);
        }
      }
    },
    onEndTag: ignore,
    onComment: ignore,
    onDoctype: ignore,
    onEof: ignore,
    onCharacter: ignore,
    onNullCharacter: ignore,
    onWhitespaceCharacter: ignore,
  });
  tokenizer.write(parsers.render(text), true);
  return targets;
}

/** Say why a target is broken, or return "" when it leads to a tracked path or to the web. */
export function problem(file, target, tracked) {
  let url;
  try {
    url = new URL(target, ORIGIN + TOP + file.split("/").map(encodeURIComponent).join("/"));
  } catch {
    return "is no valid address";
  }
  if (url.origin !== ORIGIN) {
    return OUTSIDE_SCHEMES.has(url.protocol) ? "" : `has the scheme ${url.protocol} which is not allowed`;
  }
  // Why: GitHub reads a leading slash as the repository root.
  const pathname = /^\s*[/\\]/u.test(target) ? TOP + url.pathname.slice(1) : url.pathname;
  if (!`${pathname}/`.startsWith(TOP)) {
    return "leads out of the repository";
  }
  let name;
  try {
    name = decodeURIComponent(pathname.slice(TOP.length));
  } catch {
    return "holds a broken percent escape";
  }
  const found = tracked.files.has(name) || tracked.folders.has(name.replace(/\/$/u, ""));
  return found ? "" : "leads to no tracked file or folder";
}

/** List the tracked files and folders, and the Markdown files to read. */
export function trackedPaths(root) {
  const output = git(root, "ls-files", "-z", "--stage");
  const files = new Set();
  const folders = new Set([""]);
  const markdown = [];
  for (const row of output.split("\0").filter(Boolean)) {
    const name = row.slice(row.indexOf("\t") + 1);
    const mode = row.slice(0, SYMLINK.length);
    (mode === SUBMODULE ? folders : files).add(name);
    for (let folder = path.posix.dirname(name); folder !== "."; folder = path.posix.dirname(folder)) {
      folders.add(folder);
    }
    if (mode !== SYMLINK && mode !== SUBMODULE && /\.(?:md|markdown|mdc)$/iu.test(name)) {
      markdown.push(name);
    }
  }
  return { files, folders, markdown };
}

/** Return the broken links that no exception covers, and the exceptions that expired or cover nothing. */
export function applyExceptions(broken, exceptions, today) {
  const findings = broken.filter(({ file, target }) =>
    !exceptions.some((entry) => entry.file === file && entry.targets.includes(target)));
  for (const { file, targets, until } of exceptions) {
    if (today > until) {
      findings.push({ file, target: "", reason: `exception expired on ${until}` });
    }
    for (const target of targets) {
      if (!broken.some((entry) => entry.file === file && entry.target === target)) {
        findings.push({ file, target, reason: "is an exception that covers no broken link; remove it" });
      }
    }
  }
  return findings;
}

/** Check every tracked Markdown file of a repository. */
export function scan(root, parsers, exceptions = [], today = new Date().toISOString().slice(0, 10)) {
  const tracked = trackedPaths(root);
  if (tracked.markdown.length === 0) {
    throw new Error("no tracked Markdown files");
  }
  const broken = [];
  let links = 0;
  for (const file of tracked.markdown) {
    const bytes = readFileSync(path.join(root, file));
    if (bytes.length > MAX_FILE_BYTES) {
      throw new Error(`${JSON.stringify(file)} is larger than ${MAX_FILE_BYTES} bytes`);
    }
    for (const target of linkTargets(bytes.toString("utf8"), parsers)) {
      links += 1;
      const reason = problem(file, target, tracked);
      if (reason !== "") {
        broken.push({ file, target, reason });
      }
    }
  }
  return { files: tracked.markdown.length, links, findings: applyExceptions(broken, exceptions, today) };
}

/** Print the result of a scan and return the exit status. */
function report(root, folder) {
  // Why: the exceptions name files of the repository that holds this script; in another one they would count as stale.
  const own = SELF.startsWith(realpathSync(root) + path.sep);
  const { files, links, findings } = scan(root, loadParsers(folder), own ? EXCEPTIONS : []);
  for (const { file, target, reason } of findings.slice(0, MAX_PRINTED)) {
    // Why: JSON quoting keeps control characters of a file name or a target out of the log.
    console.error(`${JSON.stringify(file)}: ${JSON.stringify(target)} ${reason}`);
  }
  if (findings.length > 0) {
    console.error(`doc-links: ${findings.length} finding(s), at most ${MAX_PRINTED} printed; each path must lead to a tracked file`);
    return 1;
  }
  console.log(`doc-links: ${links} link(s) in ${files} file(s) checked`);
  return 0;
}

/** Scan in a child process, because a busy parser cannot be stopped from its own thread. */
export function scanWithDeadline(root, folder, timeout, stdio = "inherit") {
  const child = spawnSync(process.execPath, [SELF, "--scan", root, folder], { stdio, timeout });
  if (child.error || child.signal) {
    throw new Error(`the scan did not finish: ${child.error?.message ?? child.signal}`);
  }
  return child.status;
}

/** Install the parsers, then scan. */
function main(args) {
  if (args[0] === "--scan" && args.length === 3) {
    return report(args[1], args[2]);
  }
  if (args.length > 1 || args[0]?.startsWith("-")) {
    throw new Error("usage: node tools/doc-links.mjs [repository]");
  }
  const start = args[0] ?? path.dirname(SELF);
  const root = git(start, "rev-parse", "--show-toplevel").replace(/\n$/u, "");
  const folder = mkdtempSync(path.join(tmpdir(), "doc-links-"));
  try {
    installParsers(folder);
    return scanWithDeadline(root, folder, SCAN_TIMEOUT_MS);
  } finally {
    rmSync(folder, { recursive: true, force: true });
  }
}

if (process.argv[1] && realpathSync(process.argv[1]) === SELF) {
  try {
    process.exitCode = main(process.argv.slice(2));
  } catch (error) {
    console.error(`doc-links: ${error.message}`);
    process.exitCode = 2;
  }
}
