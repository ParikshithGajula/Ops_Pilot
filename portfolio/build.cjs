const fs = require("fs");
require("esbuild-wasm").buildSync({
  entryPoints: ["portfolio/index.tsx"],
  bundle: true,
  minify: true,
  outdir: "dist-demo",
});
fs.writeFileSync(
  "dist-demo/index.html",
  '<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpsPilot · Interactive demo</title><link rel="stylesheet" href="./index.css"></head><body><div id="root" data-preview></div><script src="./index.js"></script></body></html>',
);
if (fs.existsSync("docs/walkthrough.mp4"))
  fs.copyFileSync("docs/walkthrough.mp4", "dist-demo/walkthrough.mp4");
