import occtimportjs from "occt-import-js/dist/occt-import-js.js";
import occtWasmUrl from "occt-import-js/dist/occt-import-js.wasm?url";
// import occ from "occt-import-js";
self.onmessage = async (event: MessageEvent<{ buffer: ArrayBuffer }>) => {
  const occt = await occtimportjs({
    locateFile: () => occtWasmUrl,
  });
  const result = occt.ReadStepFile(new Uint8Array(event.data.buffer), null);
  self.postMessage(result);
};
