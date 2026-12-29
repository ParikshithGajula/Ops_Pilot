const fs=require('fs')
require('esbuild-wasm').buildSync({entryPoints:['frontend/main.tsx'],bundle:true,minify:true,outdir:'dist'})
fs.writeFileSync('dist/index.html',fs.readFileSync('frontend/index.html','utf8').replace('/main.tsx','/main.js').replace('</head>','<link rel="stylesheet" href="/main.css"></head>'))
