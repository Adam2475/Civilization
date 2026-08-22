// src/game/mapAdapter.ts
export type MapSceneData = {
  width: number;
  height: number;
  tiles: Array<{ x: number; y: number; kind: 'grass' | 'water' | 'forest' }>;
  originX: number;
  originY: number;
};

export class MapAdapter {
  static fromBackend(payload: any): MapSceneData {
    const width = payload?.width ?? payload?.map?.width ?? 50;
    const height = payload?.height ?? payload?.map?.height ?? 50;

    const tiles = [];
    for (let y = 0; y < height; y++) {
      for (let x = 0; x < width; x++) {
        tiles.push({ x, y, kind: 'grass' });
      }
    }

    return {
      width,
      height,
      tiles,
      originX: 0,
      originY: 0,
    };
  }
}