#!/usr/bin/env node
/**
 * Finishes the Marp build output by copying the files a deck references.
 *
 * `marp -I docs/slides -o docs/slides/dist` converts Markdown and nothing else, so a deck that
 * references `img/scan-line-steps.svg` builds to HTML pointing at a file the output tree does not
 * contain. Mirroring the source tree's other files into `dist/` at the same relative path is what
 * makes one reference work from both places: `docs/slides/<event>/img/x.svg` is reachable as
 * `img/x.svg` from `docs/slides/<event>/index.md` and from `docs/slides/dist/<event>/index.html`
 * alike.
 *
 * The walk is written out rather than left to `fs.cpSync`, which rejects a destination nested
 * inside its source before consulting a filter — and the destination here is `docs/slides/dist`,
 * inside `docs/slides`. Markdown is skipped because Marp already emitted its HTML counterpart,
 * dot-prefixed entries are skipped because a published tree has no use for `.DS_Store`, and the
 * output directory is skipped so a second run does not copy the output back into itself.
 */
import { copyFileSync, existsSync, mkdirSync, readdirSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const REPO_ROOT = dirname(dirname(fileURLToPath(import.meta.url)));
const SOURCE_DIR = join(REPO_ROOT, "docs", "slides");
const OUTPUT_DIR = join(SOURCE_DIR, "dist");

/** True for an entry the published tree has no use for. Applied to files and directories alike. */
export function isExcluded(name) {
  return name.startsWith(".") || name.toLowerCase().endsWith(".md");
}

export function copyAssets({ sourceDir = SOURCE_DIR, outputDir = OUTPUT_DIR } = {}) {
  if (!existsSync(sourceDir)) return 0;
  let copied = 0;
  const walk = (from, to) => {
    for (const entry of readdirSync(from, { withFileTypes: true })) {
      if (isExcluded(entry.name)) continue;
      const source = join(from, entry.name);
      if (source === outputDir) continue;
      const destination = join(to, entry.name);
      if (entry.isDirectory()) {
        walk(source, destination);
      } else {
        mkdirSync(dirname(destination), { recursive: true });
        copyFileSync(source, destination);
        copied += 1;
      }
    }
  };
  walk(sourceDir, outputDir);
  return copied;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const files = copyAssets();
  console.log(`slides-assets: mirrored ${files} files into ${relative(REPO_ROOT, OUTPUT_DIR)}`);
}
