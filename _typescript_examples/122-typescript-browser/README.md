# 122 — TypeScript / WASM browser

```ts
import { initBrowser, createGrid } from "@openfluke/welvet";
await initBrowser("/assets/main.wasm");
```

Copy `node_modules/@openfluke/welvet/dist/main.wasm` into your static assets.
HTML demo: [examples/browser.html](https://github.com/openfluke/w2a/blob/main/typescript/examples/browser.html)
