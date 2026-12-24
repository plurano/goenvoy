// Exercise tools/doc-links.mjs on planted repositories, one link form each.
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import process from "node:process";
import { after, test } from "node:test";
import { fileURLToPath } from "node:url";
import { applyExceptions, EXCEPTIONS, installParsers, loadParsers, scan, scanWithDeadline, srcsetTargets } from "./doc-links.mjs";

const SCRIPT = fileURLToPath(new URL("doc-links.mjs", import.meta.url));
const VENDOR = EXCEPTIONS[0];
const MISSING = "leads to no tracked file or folder";
const OUTSIDE = "leads out of the repository";

// Why: a Git hook exports GIT_DIR and GIT_INDEX_FILE, which would point the planted repositories at the calling one.
for (const name of Object.keys(process.env).filter((key) => key.startsWith("GIT_"))) {
  delete process.env[name];
}

const work = mkdtempSync(path.join(tmpdir(), "doc-links-test-"));
after(() => rmSync(work, { recursive: true, force: true }));
const install = path.join(work, "parsers");
mkdirSync(install);
installParsers(install);
const parsers = loadParsers(install);

/** Build a repository with one upstream page, the given files and one untracked note. */
function plant(files) {
  const root = mkdtempSync(path.join(work, "repo-"));
  const all = { "docs/upstream/arr-good.md": "# Page\n", ".gitignore": ".workingdir/\n", ...files };
  for (const [name, text] of Object.entries(all)) {
    mkdirSync(path.dirname(path.join(root, name)), { recursive: true });
    writeFileSync(path.join(root, name), text);
  }
  execFileSync("git", ["-C", root, "init", "-q"]);
  execFileSync("git", ["-C", root, "add", "-A"]);
  mkdirSync(path.join(root, ".workingdir"));
  writeFileSync(path.join(root, ".workingdir/STATE.md"), "private\n");
  return root;
}

const reasons = (files) => scan(plant(files), parsers).findings.map(({ reason }) => reason);

const BROKEN = {
  // A missing file.
  without_docs_folder: ["docs/a.md", "[x](upstream/arr-nope.md)"],
  dot_step: ["docs/a.md", "[x](./upstream/arr-nope.md)"],
  parent_step: ["docs/adr/a.md", "[x](../upstream/arr-nope.md)"],
  sibling_page: ["docs/upstream/arr-good.md", "[x](arr-nope.md)"],
  definition: ["docs/a.md", "[x]\n\n[x]: upstream/arr-nope.md"],
  image: ["docs/a.md", "![x](upstream/arr-nope.png)"],
  step_inside_path: ["README.md", "[x](docs/./upstream/arr-nope.md)/../../.."],
  steps_in_anchor: ["README.md", "[x](docs//upstream/arr-nope.md#/../../..)"],
  letter_case: ["README.md", "[x](docs/Upstream/arr-good.md)"],
  character_reference: ["README.md", "[x](docs&#47;upstream/arr-nope.md)"],
  percent_encoding: ["README.md", "[x](docs/%75pstream/arr-nope.md)"],
  next_line: ["docs/a.md", "[x](\nupstream/arr-nope.md)"],
  next_quoted_line: ["docs/a.md", "> [x](\n> upstream/arr-nope.md)"],
  untracked_target: ["README.md", "[x](.workingdir/STATE.md)"],
  hidden_folder: [".github/a.md", "[x](upstream/arr-nope.md)"],
  table_cell: ["a.md", "| a |\n| - |\n| [x](nope.md) |"],
  table_cell_that_ends_code: ["a.md", "| a | b |\n| - | - |\n| `a | [x](nope.md)` |"],
  footnote: ["a.md", "a[^1]\n\n[^1]: [x](nope.md)"],
  crlf: ["a.md", "text\r\n[x](\r\nnope.md)\r\n"],
  bare_cr: ["a.md", "text\r[x](\rnope.md)\r"],
  after_front_matter: ["a.md", "---\ntitle: t\n---\n\n[x](nope.md)"],
  between_rules: ["a.md", "---\n\n[x](nope.md)\n\n---\n"],
  file_with_slash: ["README.md", "[x](docs/upstream/arr-good.md/)"],
  from_root: ["docs/a.md", "[x](/upstream/arr-good.md)"],

  // The wrong number of steps to a page that exists.
  wrong_depth: ["docs/adr/a.md", "[x](docs/upstream/arr-good.md)"],
  folder_wrong_depth: ["docs/adr/a.md", "[x](../docs/upstream)"],
  angled_with_space: ["docs/adr/a.md", "[x](<wrong ../docs/upstream/arr-good.md >)"],
  mdc_file: ["rules/a.mdc", "[x](docs/upstream/arr-good.md)"],
  html_attribute: ["docs/adr/a.md", '<a href="docs/upstream/arr-good.md">x</a>'],
  html_spaces: ["docs/adr/a.md", '<a href = "docs/upstream/arr-good.md" >x</a>'],
  html_space_after: ["docs/adr/a.md", '<a title="t" href= "docs/upstream/arr-good.md" >x</a>'],
  html_next_line: ["docs/adr/a.md", 'See <a href=\n"docs/upstream/arr-good.md">x</a>'],
  html_block: ["docs/adr/a.md", '<div>\n<a href=\n"docs/upstream/arr-good.md">x</a>\n</div>'],
  html_image: ["docs/a.md", '<img src = "docs/upstream/x.png">'],

  // Forms that lychee did not read as links.
  brackets_around_text: ["a.md", "[[a]](nope.md)"],
  brackets_in_sentence: ["a.md", "See [[1]](nope.md)."],
  brackets_inside_word: ["a.md", "a[[b]](nope.md)c"],
  html_link_in_pre: ["a.md", '<pre><a href="nope.md">x</a></pre>'],
  html_image_in_pre: ["a.md", '<pre><img src="nope.png"></pre>'],
  rel_nofollow: ["a.md", '<a rel="nofollow" href="nope.md">x</a>'],
  rel_dns_prefetch: ["a.md", '<a rel="dns-prefetch" href="nope.md">x</a>'],
  rel_preconnect: ["a.md", '<a rel="preconnect" href="nope.md">x</a>'],
  image_like_mail: ["README.md", "![x](nope@2x.png)"],
  image_like_mail_folder: ["README.md", "[x](docs/nope@2x.png)"],
  image_like_mail_reference: ["README.md", "![x](nope&#64;2x.png)"],
  brackets_in_name: ["notes[v2].md", "[x](nope.md)"],
  star_in_name: ["a*.md", "[x](nope.md)"],
  braces_in_name: ["a{b,c}.md", "[x](nope.md)"],
  backslash_in_name: ["a\\b.md", "[x](nope.md)"],
  line_break_in_name: ["a\nb.md", "[x](nope.md)"],
  upper_case_suffix: ["B.MD", "[x](nope.md)"],
  long_suffix: ["b.markdown", "[x](nope.md)"],
  mdc_copy_name: ["a.mdc", "[x](a.mdc.md)"],

  // Links inside HTML elements whose content a tree builder drops or reads as text.
  in_select: ["a.md", "<select>\n\n[x](nope.md)"],
  in_template: ["a.md", '<template><a href="nope.md">x</a></template>'],
  after_title: ["a.md", "a <title> [x](nope.md)"],
  after_frameset: ["a.md", "<frameset>\n\n[x](nope.md)"],
  source_srcset: ["a.md", '<picture><source srcset="docs/upstream/arr-good.md 1x, nope.png 2x"></picture>'],
  video_poster: ["a.md", '<video poster="nope.png"></video>'],
  svg_link: ["a.md", '<svg><a xlink:href="nope.md">x</a></svg>'],
};

for (const [name, [file, text]] of Object.entries(BROKEN)) {
  test(`broken: ${name}`, () => assert.deepEqual(reasons({ [file]: `${text}\n` }), [MISSING]));
}

const LEAVING = {
  above_repository: "[x](../tracked)",
  above_repository_encoded: "[x](%2e%2e/tracked)",
  above_repository_html: '<a href="../files">x</a>',
  back_by_name: "[x](../repository/docs/upstream/arr-good.md)",
  system_file: "![x](../../../../../../etc/passwd)",
  parent_folder: "[x](..)",
};

for (const [name, text] of Object.entries(LEAVING)) {
  test(`leaves the repository: ${name}`, () => assert.deepEqual(reasons({ "README.md": text }), [OUTSIDE]));
}

const REFUSED = {
  "[x](file:///etc/passwd)": "has the scheme file: which is not allowed",
  "[x](htps://example.test/a.md)": "has the scheme htps: which is not allowed",
  "[x](docs/%ff.md)": "holds a broken percent escape",
  "[x](https://)": "is no valid address",
};

for (const [text, reason] of Object.entries(REFUSED)) {
  test(`refused: ${text}`, () => assert.deepEqual(reasons({ "README.md": text }), [reason]));
}

const GOOD = {
  link: ["docs/a.md", "[x](upstream/arr-good.md#page)"],
  definition: ["docs/a.md", '[x]\n\n[x]: upstream/arr-good.md "t"'],
  html: ["docs/a.md", '<a href = "upstream/arr-good.md" >x</a>'],
  folder: ["docs/adr/a.md", "[x](../upstream/)"],
  folder_without_slash: ["docs/adr/a.md", "[x](../upstream)"],
  repository_root: ["docs/a.md", "[x](../)"],
  mdc: ["rules/a.mdc", "[x](../docs/upstream/arr-good.md)"],
  brackets_in_name: ["docs/notes[v2].md", "[x](upstream/arr-good.md)"],
  at_in_name: ["docs/a@2x.md", "[x](a@2x.md)"],
  space_and_percent: ["docs/a 100%.md", "[x](<a 100%25.md>)"],
  letters_outside_ascii: ["docs/é.md", "[x](é.md) [y](%C3%A9.md)"],
  mail_address: ["docs/a.md", "[x](mailto:a@example.test)"],
  mail_address_in_text: ["docs/a.md", "Write to a@example.test or <b@example.test>."],
  from_root: ["docs/a.md", "[x](/docs/upstream/arr-good.md)"],
  footnote: ["a.md", "a[^1]\n\n[^1]: [x](docs/)"],
  image_in_address: ["docs/a.md", "![x](data:image/png;base64,AA==)"],
  own_anchor: ["docs/a.md", "[x](#page) [y](?plain=1)"],
  web_address: ["docs/a.md", "[x](https://example.test/upstream/arr-nope.md)"],
  web_address_with_user: ["docs/a.md", "[x](https://a@example.test/x)"],
  web_address_of_page: ["docs/a.md", "[x](//example.test/nope.md)"],
  code: ["docs/a.md", "`[x](upstream/arr-nope.md)`"],
  fenced_code: ["docs/a.md", '```html\n<a href="nope.md">x</a>\n[x](nope.md)\n```'],
  comment: ["docs/a.md", "<!-- [x](nope.md) <a href='nope.md'>x</a> -->"],
  // A line that starts with ">" is a quote, so this text holds no link in CommonMark.
  html_quote: ["docs/adr/a.md", '<a href=\n"docs/upstream/arr-good.md"\n>x</a>'],
  // An HTML block that starts with <pre> goes on over blank lines up to </pre> (CommonMark 0.31.2, section 4.6), so this is text.
  markdown_in_pre: ["a.md", "<pre>\n\n[x](nope.md)\n\n</pre>"],
};

for (const [name, [file, text]] of Object.entries(GOOD)) {
  test(`good: ${name}`, () => assert.deepEqual(reasons({ [file]: `${text}\n` }), []));
}

test("a Markdown file beside an .mdc file of the same name is read", () => {
  assert.deepEqual(reasons({ "rules/a.mdc": "plain\n", "rules/a.mdc.md": "[x](nope.md)\n" }), [MISSING]);
});

test("a link to a tracked symlink passes, and a symlink to a private file is not read", () => {
  const root = plant({ "a.md": "[x](link.md)\n" });
  writeFileSync(path.join(work, "private.md"), "[x](nope.md)\n");
  symlinkSync(path.join(work, "private.md"), path.join(root, "link.md"));
  execFileSync("git", ["-C", root, "add", "-A"]);
  assert.deepEqual(scan(root, parsers), { files: 2, links: 1, findings: [] });
});

test("srcset addresses are split as the HTML standard splits them", () => {
  assert.deepEqual(srcsetTargets(" , a,b.png 100w (x,y), c.png, d.png 2x,,e.png"), ["a,b.png", "c.png", "d.png", "e.png"]);
  assert.deepEqual(srcsetTargets(""), []);
  assert.deepEqual(srcsetTargets("a.png (never closed, b.png"), ["a.png"]);
});

test("an exception holds up to its last day, for its exact links only", () => {
  const broken = VENDOR.targets.map((target) => ({ file: VENDOR.file, target, reason: MISSING }));
  const other = { file: "a.md", target: VENDOR.targets[0], reason: MISSING };
  assert.deepEqual(applyExceptions(broken, EXCEPTIONS, VENDOR.until), []);
  assert.deepEqual(applyExceptions([...broken, other], EXCEPTIONS, VENDOR.until), [other]);
  const sibling = { file: VENDOR.file, target: "nope.md", reason: MISSING };
  assert.deepEqual(applyExceptions([...broken, sibling], EXCEPTIONS, VENDOR.until), [sibling]);
  assert.match(applyExceptions(broken, EXCEPTIONS, "2027-04-24")[0].reason, /expired/u);
  assert.match(applyExceptions(broken.slice(1), EXCEPTIONS, VENDOR.until)[0].reason, /covers no broken link/u);
});

test("odd input stops the check instead of passing it", () => {
  const root = plant({ "big.md": "a".repeat(1024 * 1024 + 1) });
  assert.throws(() => scan(root, parsers), /larger than/u);
  rmSync(path.join(root, "big.md"));
  assert.throws(() => scan(root, parsers), /ENOENT/u);
  const empty = plant({});
  execFileSync("git", ["-C", empty, "rm", "-q", "-f", "docs/upstream/arr-good.md"]);
  assert.throws(() => scan(empty, parsers), /no tracked Markdown/u);
});

test("large hostile files end within the deadline", () => {
  const size = 32 * 1024;
  const texts = ["[", "![", "[a](", "[a](docs/) ", "> ", "<a ", '<a href="', "`a``", "|a", "[a]: b\n"];
  const root = plant(Object.fromEntries(texts.map((text, index) => [`h${index}.md`, text.repeat(size / text.length)])));
  assert.equal(scanWithDeadline(root, install, 60_000, "ignore"), 0);
});

test("a file that keeps the parser busy ends in an error", () => {
  const root = plant({ "slow.md": "_a*".repeat(100_000) });
  assert.throws(() => scanWithDeadline(root, install, 2_000, "ignore"), /did not finish/u);
});

test("the command reports findings with status 1 and errors with status 2", () => {
  // Why: a Git hook exports GIT_DIR; the command must still read the given repository.
  const env = { ...process.env, GIT_DIR: path.join(plant({ "b.md": "[x](docs/)\n" }), ".git") };
  const run = (...args) => spawnSync(process.execPath, [SCRIPT, ...args], { encoding: "utf8", env });
  const bad = run(plant({ "a.md": "[x](nope.md)\n" }));
  assert.equal(bad.status, 1);
  assert.match(bad.stderr, /"a\.md": "nope\.md" leads to no tracked file or folder/u);
  assert.equal(run(plant({ "a.md": "[x](docs/)\n" })).status, 0);
  assert.equal(run("--help").status, 2);
  assert.equal(run(work).status, 2);
});
