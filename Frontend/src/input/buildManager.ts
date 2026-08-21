/*
 * Gestisce lo stato e il comportamento visivo del posizionamento degli edifici in tempo reale
 * (la cosiddetta "Ghost Mesh"). Verifica la disponibilità delle risorse (legname) e la 
 * sovrapposizione geometrica con altre entità prima di inviare la richiesta di costruzione al server.
 */

import * as THREE from 'three';
import { GameEngine } from '../core/engine';

export class BuildManager {
  private engine: GameEngine;
  private activeGhostType: string | null = null;
  private ghostMesh: THREE.Mesh | null = null;
  private buildModeActive = false;

  constructor(engine: GameEngine) {
    this.engine = engine;
  }

  public isBuildModeActive(): boolean {
    return this.buildModeActive;
  }

  public getGhostMesh(): THREE.Mesh | null {
    return this.ghostMesh;
  }

  public getActiveGhostType(): string | null {
    return this.activeGhostType;
  }

  public triggerBuild(buildingType: string, selectedIDs: number[]) {
    if (selectedIDs.length === 0) return;

    const woodText = document.getElementById('hud-wood')?.innerText || '0';
    const currentWood = parseInt(woodText, 10);
    const cost = buildingType === 'house' ? 30 : 100;

    if (currentWood < cost) {
      console.warn("Legname insufficiente per pianificare l'edificio.");
      return;
    }

    this.cancelBuildMode();

    this.activeGhostType = buildingType;
    this.buildModeActive = true;

    const geom = new THREE.BoxGeometry(1.8, 0.8, 1.8);
    const mat = new THREE.MeshLambertMaterial({
      color: 0x22c55e,
      transparent: true,
      opacity: 0.5
    });

    this.ghostMesh = new THREE.Mesh(geom, mat);
    this.engine.scene.add(this.ghostMesh);
  }

  public validateBuildPlacement(x: number, z: number): boolean {
    const cost = this.activeGhostType === 'house' ? 30 : 100;
    const currentWood = parseInt(document.getElementById('hud-wood')?.innerText || '0', 10);
    if (currentWood < cost) return false;

    for (const ent of this.engine.entitiesState.values()) {
      if (ent.type === 'villager') continue;
      const dx = Math.abs(ent.current_x - x);
      const dz = Math.abs(ent.current_y - z);
      if (dx < 1.5 && dz < 1.5) {
        return false;
      }
    }
    return true;
  }

  public confirmBuildPlacement() {
    if (!this.ghostMesh || !this.activeGhostType) return;

    const buildX = Math.round(this.ghostMesh.position.x);
    const buildZ = Math.round(this.ghostMesh.position.z);

    if (!this.validateBuildPlacement(buildX, buildZ)) {
      console.warn("Spazio ostruito o risorse non idonee.");
      return;
    }

    this.engine.network.send('BUILD', {
      building_type: this.activeGhostType,
      tile_x: buildX,
      tile_y: buildZ
    });

    this.cancelBuildMode();
  }

  public cancelBuildMode() {
    this.buildModeActive = false;
    this.activeGhostType = null;
    if (this.ghostMesh) {
      this.engine.scene.remove(this.ghostMesh);
      this.ghostMesh = null;
    }
  }
}