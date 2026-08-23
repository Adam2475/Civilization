import * as THREE from 'three';
import { GameEngine } from '../core/engine';

export class SelectionManager {
  private engine: GameEngine;
  private selectedUnitIDs: number[] = [];

  constructor(engine: GameEngine) {
    this.engine = engine;
  }

  public getSelectedIDs(): number[] {
    return this.selectedUnitIDs;
  }

  public selectSingle(id: number | null) {
    if (id !== null) {
      this.selectedUnitIDs = [id];
    } else {
      this.selectedUnitIDs = [];
    }
    this.refreshSelectionUI();
  }

  public selectBox(rect: { left: number; top: number; right: number; bottom: number }) {
    const activeSelected: number[] = [];
    const units = this.engine.unitRenderer.getUnits();
    const tempV = new THREE.Vector3();

    for (const [id, unit] of units.entries()) {
      tempV.setFromMatrixPosition(unit.mesh.matrixWorld);
      tempV.project(this.engine.camera);

      const screenX = (tempV.x * 0.5 + 0.5) * window.innerWidth;
      const screenY = (-(tempV.y * 0.5) + 0.5) * window.innerHeight;

      if (
        screenX >= rect.left &&
        screenX <= rect.right &&
        screenY >= rect.top &&
        screenY <= rect.bottom
      ) {
        activeSelected.push(id);
      }
    }

    this.selectedUnitIDs = activeSelected;
    this.refreshSelectionUI();
  }

  public refreshSelectionUI() {
    // Recuperiamo il servizio bridge di Angular agganciato all'engine principale
    const bridge = (this.engine as any).angularBridge;
    if (!bridge) return;

    if (this.selectedUnitIDs.length === 0) {
      bridge.selectedUnits.set([]);
      return;
    }

    const mappedUnits = this.selectedUnitIDs.map(id => {
      const entState = this.engine.entitiesState.get(id);
      if (!entState) return null;

      // Mappiamo le statistiche e le informazioni logiche da inviare alla UI reattiva
      return {
        id: entState.id,
        type: entState.type,
        state: entState.state || 'idle',
        health: entState.health || 25,
        maxHealth: entState.type === 'villager' ? 25 : 100,
        carryingType: entState.carrying_type,
        carryingQty: entState.carrying_qty,
        maxCarrying: entState.max_carrying || 10,
        gender: entState.gender,
        
        // Statistiche fisse calcolate in base al tipo
        attack: entState.type === 'villager' ? 3 : 8,
        armor: entState.type === 'villager' ? 0 : 2,
        speed: entState.type === 'villager' ? 1.0 : 1.2
      };
    }).filter(u => u !== null);

    // Esegue il push delle unità mappate direttamente nel Signal di Angular
    bridge.selectedUnits.set(mappedUnits);
  }
}