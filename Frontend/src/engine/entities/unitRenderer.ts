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
    const rotationSpeed = 0.20; // Velocità di rotazione (più è alto, più ruota velocemente)

    for (const [, unit] of this.units.entries()) {
      const currentX = unit.mesh.position.x;
      const currentZ = unit.mesh.position.z;

      // Spostamento della posizione
      unit.mesh.position.x = THREE.MathUtils.lerp(
        currentX,
        unit.targetX,
        lerpFactor
      );

      unit.mesh.position.z = THREE.MathUtils.lerp(
        currentZ,
        unit.targetY,
        lerpFactor
      );

      // Calcolo della direzione di movimento rispetto al target logico
      const dx = unit.targetX - unit.mesh.position.x;
      const dz = unit.targetY - unit.mesh.position.z;

      // Applichiamo la rotazione solo se l'unità si sta muovendo in modo significativo
      if (Math.abs(dx) > 0.02 || Math.abs(dz) > 0.02) {
        // Calcola l'angolo target sull'asse Y (nota: a seconda dell'orientamento del modello originale, 
        // potrebbe essere necessario sommare un offset come Math.PI o Math.PI / 2)
        const targetAngle = Math.atan2(dx, dz);

        // Risolve il problema del passaggio diretto 0-360 gradi calcolando la differenza minima
        let angleDiff = targetAngle - unit.mesh.rotation.y;
        angleDiff = Math.atan2(Math.sin(angleDiff), Math.cos(angleDiff));

        unit.mesh.rotation.y += angleDiff * rotationSpeed;
      }
    }
  }
}