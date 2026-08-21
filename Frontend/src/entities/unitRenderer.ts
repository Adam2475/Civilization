import * as THREE from 'three';
import { EntityNetwork } from '../core/network';
import { AssetLoader } from '../core/assetLoader';

interface VisualUnit {
  mesh: THREE.Object3D; // Modificato da Mesh a Object3D per supportare i modelli GLTF complessi
  targetX: number;
  targetY: number;
}

export class UnitRenderer {
  private scene: THREE.Scene;
  private assetLoader: AssetLoader;
  private units: Map<number, VisualUnit> = new Map();

  constructor(scene: THREE.Scene, assetLoader: AssetLoader) {
    this.scene = scene;
    this.assetLoader = assetLoader;
  }

  public getUnits(): Map<number, VisualUnit> {
    return this.units;
  }

  public update(entities: EntityNetwork[]) {
    const activeIDs = new Set<number>();

    for (const ent of entities) {
      if (ent.type !== 'villager') continue;

      activeIDs.add(ent.id);

      if (!this.units.has(ent.id)) {
        this.createUnit(ent);
      } else {
        const unit = this.units.get(ent.id)!;
        unit.targetX = ent.current_x;
        unit.targetY = ent.current_y;
      }
    }

    for (const [id, unit] of this.units.entries()) {
      if (!activeIDs.has(id)) {
        this.scene.remove(unit.mesh);
        this.units.delete(id);
      }
    }
  }

  private createUnit(ent: EntityNetwork) {
    // Determina quale modello caricare in base al genere logico assegnato
    const assetKey = ent.gender === 'f' ? 'villagerFemale' : 'villagerMale';
    const model = this.assetLoader.getClone(assetKey);

    model.position.set(ent.current_x, 0, ent.current_y);
    model.userData = { id: ent.id, type: 'villager' };

    this.scene.add(model);
    this.units.set(ent.id, {
      mesh: model,
      targetX: ent.current_x,
      targetY: ent.current_y,
    });
  }

  public interpolatePositions() {
    const lerpFactor = 0.15;

    for (const [, unit] of this.units.entries()) {
      unit.mesh.position.x = THREE.MathUtils.lerp(
        unit.mesh.position.x,
        unit.targetX,
        lerpFactor
      );

      unit.mesh.position.z = THREE.MathUtils.lerp(
        unit.mesh.position.z,
        unit.targetY,
        lerpFactor
      );
    }
  }
}