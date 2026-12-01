declare module "occt-import-js/dist/occt-import-js.js" {
  interface OcctMesh {
    name: string;
    attributes: {
      position: { array: number[] };
      normal: { array: number[] };
    };
    index: { array: number[] };
    color?: [number, number, number];
  }
  interface OcctResult {
    success: boolean;
    root: unknown;
    meshes: OcctMesh[];
  }
  interface OcctModule {
    ReadStepFile(content: Uint8Array, params: null): OcctResult;
  }
  export default function occtimportjs(options?: {
    locateFile?: (path: string) => string;
  }): Promise<OcctModule>;
}
