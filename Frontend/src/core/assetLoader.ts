import * as THREE from 'three';
import { GLTFLoader, GLTF } from 'three/examples/jsm/loaders/GLTFLoader.js';

export class AssetLoader {
  private loader = new GLTFLoader();
  private cache: Map<string, GLTF> = new Map();

  public async loadAll(): Promise<void> {
    const base = (import.meta as any).env?.BASE_URL ?? '/';

    const assets: { [key: string]: string } = {
      house: `${base}assets/models/house_wooden.glb`,
      townCenter: `${base}assets/models/townhall.glb`,
      tree: `${base}assets/models/tree_pine.glb`,
      villagerMale: `${base}assets/models/villager_male.glb`,
      villagerFemale: `${base}assets/models/villager_female.glb`,
      storage: `${base}assets/models/wood_deposit.glb`,
    };

    const entries = Object.entries(assets);

    await Promise.all(
      entries.map(([key, url]) => {
        return new Promise<void>((resolve, reject) => {
          this.loader.load(
            url,
            (gltf) => {
              this.cache.set(key, gltf);
              resolve();
            },
            undefined,
            (error) => {
              console.error(`Errore durante il caricamento dell'asset ${key} (${url}):`, error);
              reject(error);
            }
          );
        });
      })
    );
  }

  /**
   * Restituisce un clone sicuro del modello 3D precaricato.
   * I cloni generati da Three.js condividono le geometrie e i materiali originali.
   */
  public getClone(key: string): THREE.Object3D {
    const gltf = this.cache.get(key);
    if (!gltf) {
      // Fallback minimale in caso di asset mancante
      const mesh = new THREE.Mesh(
        new THREE.BoxGeometry(0.8, 0.8, 0.8),
        new THREE.MeshLambertMaterial({ color: 0xff00ff })
      );
      return mesh;
    }

    const clone = gltf.scene.clone();

    // Abilita la generazione e ricezione delle ombre per tutte le geometrie figlie del modello
    clone.traverse((child) => {
      if ((child as THREE.Mesh).isMesh) {
        child.castShadow = true;
        child.receiveShadow = true;
      }
    });

    return clone;
  }
}