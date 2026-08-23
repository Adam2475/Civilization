import * as THREE from 'three';
import { EntityNetwork } from '../core/network';
import { AssetLoader } from '../core/assetLoader';

export class MapRenderer {
  private scene: THREE.Scene;
  private assetLoader: AssetLoader;
  private renderedEntities: Map<number, THREE.Object3D> = new Map();
  private terrainGroup: THREE.Group | null = null;

  // Manteniamo le geometrie di base solo per il reticolo del terreno
  private geometries = {
    tile: new THREE.BoxGeometry(0.95, 0.05, 0.95),
  };

  private materials = {
    tile: new THREE.MeshLambertMaterial({ color: 0x37662c }),
  };

  constructor(scene: THREE.Scene, assetLoader: AssetLoader) {
    this.scene = scene;
    this.assetLoader = assetLoader;
    // this.generateVisualTerrain();
  }

  // private generateVisualTerrain() {
  //   const size = 20;
  //   const tileGroup = new THREE.Group();

  //   for (let x = 0; x < size; x++) {
  //     for (let z = 0; z < size; z++) {
  //       const isOffset = (x + z) % 2 === 0;
  //       const material = isOffset 
  //         ? new THREE.MeshLambertMaterial({ color:  0x37662c  }) 
  //         : this.materials.tile;

  //       const tileMesh = new THREE.Mesh(this.geometries.tile, material);
  //       tileMesh.position.set(x, -0.025, z);
  //       tileMesh.receiveShadow = true;
  //       tileGroup.add(tileMesh);
  //     }
  //   }
  //   this.scene.add(tileGroup);
  // }

  // Chiamato dal GameEngine quando riceve i dati iniziali dal server
  public initMap(sector: { x_offset: number; y_offset: number; size: number }) {
    if (this.terrainGroup) {
      this.scene.remove(this.terrainGroup);
    }

    this.terrainGroup = new THREE.Group();
    const startX = sector.x_offset;
    const startY = sector.y_offset;
    const size = sector.size;

    for (let x = startX; x < startX + size; x++) {
      for (let z = startY; z < startY + size; z++) {
        const isOffset = (x + z) % 2 === 0;
        const material = isOffset 
          ? new THREE.MeshLambertMaterial({ color: 0x37662c }) 
          : this.materials.tile;

        const tileMesh = new THREE.Mesh(this.geometries.tile, material);
        // Posiziona le tessere esattamente usando le coordinate globali del settore
        tileMesh.position.set(x, -0.025, z);
        tileMesh.receiveShadow = true;
        this.terrainGroup.add(tileMesh);
      }
    }
    this.scene.add(this.terrainGroup);
  }

  public update(entities: EntityNetwork[]) {
    const activeIDs = new Set<number>();

    for (const ent of entities) {
      if (ent.type === 'villager') continue;

      activeIDs.add(ent.id);

      if (!this.renderedEntities.has(ent.id)) {
        this.createStaticEntity(ent);
      }
    }

    for (const [id, object] of this.renderedEntities.entries()) {
      if (!activeIDs.has(id)) {
        this.scene.remove(object);
        this.renderedEntities.delete(id);
      }
    }
  }

  private createStaticEntity(ent: EntityNetwork) {
    let model: THREE.Object3D;

    switch (ent.type) {
      case 'town_center':
      case 'townhall':
      case 'player':
      case '1': // Nel caso in cui il backend invii l'enum numerico (TypePlayer = 1)
        model = this.assetLoader.getClone('townCenter');
        model.position.set(ent.current_x + 1, 0, ent.current_y + 1);
        break;

      case 'house':
        model = this.assetLoader.getClone('house');
        // Centratura logica per ingombro 2x2 celle
        model.position.set(ent.current_x + 0.5, 0, ent.current_y + 0.5);
        break;

      case 'storage':
        model = this.assetLoader.getClone('storage');
        // Centratura logica per ingombro 2x2 celle
        model.position.set(ent.current_x + 0.5, 0, ent.current_y + 0.5);
        break;

      case 'tree':
        model = this.assetLoader.getClone('tree');
        model.position.set(ent.current_x, 0, ent.current_y);
        break;

      default:
        return;
    }

    model.userData = { id: ent.id, type: ent.type };
    this.scene.add(model);
    this.renderedEntities.set(ent.id, model);
  }
}
