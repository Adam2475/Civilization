/*
 * Gestisce l'elenco delle entità selezionate (ID) ed esegue il rendering dei dettagli della 
 * selezione aggiornando gli elementi HTML del DOM (selection-details e commands-container).
 */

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
    const uiElement = document.getElementById('selection-details');
    const commandsContainer = document.getElementById('commands-container');
    if (!uiElement) return;

    if (this.selectedUnitIDs.length === 0) {
      uiElement.innerHTML = 'Nessuna unità o edificio selezionato.';
      if (commandsContainer) commandsContainer.style.display = 'none';
      return;
    }

    const firstID = this.selectedUnitIDs[0];
    const entState = this.engine.entitiesState.get(firstID);

    if (!entState) {
      uiElement.innerHTML = 'Nessuna unità o edificio selezionato.';
      if (commandsContainer) commandsContainer.style.display = 'none';
      return;
    }

    const hasVillager = this.selectedUnitIDs.some(id => {
      const state = this.engine.entitiesState.get(id);
      return state && state.type === 'villager';
    });

    if (commandsContainer) {
      commandsContainer.style.display = hasVillager ? 'block' : 'none';
    }

    if (this.selectedUnitIDs.length > 1) {
      uiElement.innerHTML = `
        <div class="space-y-1">
          <p class="font-bold text-yellow-500">🧑 GRUPPO DI VILLAGER</p>
          <p>Unità selezionate: <span class="text-white">${this.selectedUnitIDs.length}</span></p>
          <p>Stato: <span class="text-emerald-400">Pronti</span></p>
        </div>
      `;
      return;
    }

    if (entState.type === 'villager') {
      let carryDetails = '<p class="text-[11px] text-slate-500">Zaino vuoto</p>';
      
      if (entState.carrying_qty && entState.carrying_qty > 0) {
        const resourceLabel = entState.carrying_type === 'tree' ? '🪵 LEGNO' : entState.carrying_type?.toUpperCase();
        carryDetails = `
          <p class="text-xs text-yellow-500 font-bold">
            Carico: <span class="text-white">${entState.carrying_qty}/${entState.max_carrying} ${resourceLabel}</span>
          </p>
        `;
      }

      uiElement.innerHTML = `
        <div class="space-y-1">
          <p class="font-bold text-yellow-500">🧑 VILLAGER (Unità)</p>
          <p>ID Entità: <span class="text-white">${firstID}</span></p>
          <p>Azione: <span class="text-yellow-400 font-bold">${entState.state.toUpperCase()}</span></p>
          <p>Salute: <span class="text-emerald-400">${entState.health}/25 HP</span></p>
          <div class="mt-2 pt-1 border-t border-slate-800">
            ${carryDetails}
          </div>
        </div>
      `;
    } else if (entState.type === 'tree') {
      uiElement.innerHTML = `
        <div class="space-y-1">
          <p class="font-bold text-yellow-500">🪵 ALBERO (Risorsa)</p>
          <p>ID Entità: <span class="text-white">${firstID}</span></p>
          <p>Legna rimanente: <span class="text-yellow-400 font-bold">${entState.health}/200</span></p>
        </div>
      `;
    } else {
      uiElement.innerHTML = `
        <div class="space-y-1">
          <p class="font-bold text-yellow-500">🏢 ${entState.type.toUpperCase()}</p>
          <p>ID Entità: <span class="text-white">${firstID}</span></p>
          <p>Stato: <span class="text-emerald-400">Completo</span></p>
        </div>
      `;
    }
  }
}