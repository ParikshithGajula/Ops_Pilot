const fs = require("fs");
require("esbuild-wasm").buildSync({
  entryPoints: ["frontend/demo/index.tsx"],
  bundle: true,
  minify: true,
  outdir: "dist-demo",
});
fs.writeFileSync(
  "dist-demo/index.html",
  '<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>OpsPilot · Interactive demo</title><link rel="stylesheet" href="./index.css"></head><body><div id="root" data-preview></div><script src="./index.js"></script></body></html>',
);
