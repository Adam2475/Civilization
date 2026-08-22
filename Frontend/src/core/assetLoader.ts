import * as THREE from 'three';
import { GLTFLoader, GLTF } from 'three/examples/jsm/loaders/GLTFLoader.js';

// Interfaccia per definire i parametri di normalizzazione di ciascun modello
interface AssetConfig {
  url: string;
  scale: number;    // Scala uniforme da applicare al modello
  yOffset: number;  // Correzione dell'altezza (asse Y)
  xOffset?: number; // Correzione orizzontale (asse X) - opzionale, default 0
  zOffset?: number; // Correzione orizzontale (asse Z) - opzionale, default 0
  yRotation?: number;
}

export class AssetLoader {
  private loader = new GLTFLoader();
  private cache: Map<string, GLTF> = new Map();

  public async loadAll(): Promise<void> {
    const base = (import.meta as any).env?.BASE_URL ?? '/';

    // Tabella di configurazione con URL dinamici basati su 'base'
    const assetConfigs: { [key: string]: AssetConfig } = {
      townCenter: { 
        url: `${base}assets/models/townhall.glb`, 
        scale: 0.85,     
        yOffset: 0.0,
        xOffset: 0.0,
        zOffset: 0.0
      },
      house: { 
        url: `${base}assets/models/house_wooden.glb`, 
        scale: 0.35, 
        yOffset: 0.0,
        xOffset: 0.0,
        zOffset: 0.0
      },
      storage: { 
        url: `${base}assets/models/wood_deposit.glb`, 
        scale: 0.10, 
        yOffset: 0.0,
        xOffset: 0.0,
        zOffset: 0.0
      },
      tree: { 
        url: `${base}assets/models/tree_pine.glb`, 
        scale: 1.0, 
        yOffset: 0.0,
        xOffset: 4,
        zOffset: -3.3
      },
      villagerMale: { 
        url: `${base}assets/models/villager_male.glb`, 
        scale: 0.15, 
        yOffset: 1.5,
        xOffset: 0.0,
        zOffset: 0.0
      },
      villagerFemale: { 
        url: `${base}assets/models/villager_female.glb`, 
        scale: 0.8, 
        yOffset: 1,
        xOffset: 0.0,
        zOffset: 0.0,
        yRotation: Math.PI
      },
    };

    const entries = Object.entries(assetConfigs);

    await Promise.all(
      entries.map(([key, config]) => {
        return new Promise<void>((resolve, reject) => {
          this.loader.load(
            config.url,
            (gltf) => {
              this.cache.set(key, gltf);
              // Salviamo temporaneamente la config associata per usarla nel getClone
              (gltf as any)._config = config;
              resolve();
            },
            undefined,
            (error) => {
              console.error(`Errore nel caricamento dell'asset: ${key} (${config.url})`, error);
              reject(error);
            }
          );
        });
      })
    );
  }

  /**
   * Genera un Object3D incapsulato in un gruppo di coordinate locale,
   * applicando le correzioni di scala, altezza e posizione specificate.
   */
  public getClone(key: string): THREE.Object3D {
    const gltf = this.cache.get(key);
    const wrapperGroup = new THREE.Group();

    if (!gltf) {
      // Fallback visivo se il modello non esiste
      const placeholder = new THREE.Mesh(
        new THREE.BoxGeometry(0.8, 0.8, 0.8),
        new THREE.MeshLambertMaterial({ color: 0xff00ff })
      );
      placeholder.position.y = 0.4;
      wrapperGroup.add(placeholder);
      return wrapperGroup;
    }

    const config: AssetConfig = (gltf as any)._config;
    const modelClone = gltf.scene.clone();

    // 1. Applica il ridimensionamento
    modelClone.scale.setScalar(config.scale);

    // 2. Applica gli offset di posizione
    modelClone.position.x = config.xOffset || 0.0;
    modelClone.position.y = config.yOffset;
    modelClone.position.z = config.zOffset || 0.0;

    // 3. Applica la rotazione iniziale se presente
    if (config.yRotation !== undefined) {
      modelClone.rotation.y = config.yRotation;
    }

    // Abilita ombreggiature sul modello clonato
    modelClone.traverse((child) => {
      if ((child as THREE.Mesh).isMesh) {
        child.castShadow = true;
        child.receiveShadow = true;
      }
    });

    wrapperGroup.add(modelClone);
    return wrapperGroup;
  }
}