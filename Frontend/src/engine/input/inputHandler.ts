/*
 * Questo è il coordinatore principale. Gestisce gli eventi di basso livello del mouse e della tastiera 
 * (mousedown, mousemove, mouseup, contextmenu, keydown) e ne distribuisce la logica ai sottomoduli corretti
 * in base allo stato attuale (se si è in modalità costruzione, selezione o comando).
 */

import * as THREE from 'three';
import { GameEngine } from '../core/engine';
import { RaycasterHelper } from './raycaster';
import { SelectionManager } from './selectionManager';
import { DragSelector } from './dragSelector';
import { BuildManager } from './buildManager';

export class InputHandler {
  private engine: GameEngine;
  private raycasterHelper: RaycasterHelper;
  private selectionManager: SelectionManager;
  private dragSelector: DragSelector;
  private buildManager: BuildManager;

  private mouse = new THREE.Vector2();

  constructor(engine: GameEngine) {
    this.engine = engine;
    this.raycasterHelper = new RaycasterHelper(engine);
    this.selectionManager = new SelectionManager(engine);
    this.dragSelector = new DragSelector();
    this.buildManager = new BuildManager(engine);

    this.initEvents();
  }

  private initEvents() {
    const container = document.getElementById('canvas-container');
    if (!container) return;

    container.addEventListener('contextmenu', (e) => e.preventDefault());
    container.addEventListener('mousedown', (e) => this.onMouseDown(e));
    container.addEventListener('mousemove', (e) => this.onMouseMove(e));
    window.addEventListener('mouseup', (e) => this.onMouseUp(e));

    window.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && this.buildManager.isBuildModeActive()) {
        this.buildManager.cancelBuildMode();
      }
    });
  }

  private onMouseDown(e: MouseEvent) {
    if (e.button === 0) {
      if (this.buildManager.isBuildModeActive()) {
        this.buildManager.confirmBuildPlacement();
        return;
      }
      this.dragSelector.startDrag(e.clientX, e.clientY);
    } else if (e.button === 2) {
      if (this.buildManager.isBuildModeActive()) {
        this.buildManager.cancelBuildMode();
        return;
      }
      this.handleRightClickCommand(e);
    }
  }

  private onMouseMove(e: MouseEvent) {
    this.mouse.x = (e.clientX / window.innerWidth) * 2 - 1;
    this.mouse.y = -(e.clientY / window.innerHeight) * 2 + 1;

    if (this.buildManager.isBuildModeActive() && this.buildManager.getGhostMesh()) {
      const intersectionPoint = this.raycasterHelper.getIntersectionPoint(this.mouse);
      if (intersectionPoint) {
        const snapX = Math.round(intersectionPoint.x);
        const snapZ = Math.round(intersectionPoint.z);
        const ghostMesh = this.buildManager.getGhostMesh()!;
        ghostMesh.position.set(snapX, 0.4, snapZ);

        const isValid = this.buildManager.validateBuildPlacement(snapX, snapZ);
        (ghostMesh.material as THREE.MeshLambertMaterial).color.setHex(isValid ? 0x22c55e : 0xef4444);
      }
      return;
    }

    this.dragSelector.updateDrag(e.clientX, e.clientY);
  }

  private onMouseUp(e: MouseEvent) {
    if (e.button !== 0 || !this.dragSelector.getIsDragging()) return;
    this.dragSelector.endDrag();

    const dragDistance = this.dragSelector.getDragDistance(e.clientX, e.clientY);

    this.mouse.x = (e.clientX / window.innerWidth) * 2 - 1;
    this.mouse.y = -(e.clientY / window.innerHeight) * 2 + 1;

    if (dragDistance < 6) {
      this.handleSingleSelection();
    } else {
      const rect = this.dragSelector.getSelectionRect(e.clientX, e.clientY);
      this.selectionManager.selectBox(rect);
    }
  }

  private handleSingleSelection() {
    const hitObject = this.raycasterHelper.getFirstIntersectedObject(this.mouse);
    if (hitObject && hitObject.userData && hitObject.userData.id) {
      this.selectionManager.selectSingle(hitObject.userData.id);
    } else {
      this.selectionManager.selectSingle(null);
    }
  }

  private handleRightClickCommand(e: MouseEvent) {
    const selectedIDs = this.selectionManager.getSelectedIDs();
    if (selectedIDs.length === 0) return;

    this.mouse.x = (e.clientX / window.innerWidth) * 2 - 1;
    this.mouse.y = -(e.clientY / window.innerHeight) * 2 + 1;

    const hitObject = this.raycasterHelper.getFirstIntersectedObject(this.mouse);
    if (hitObject && hitObject.userData && hitObject.userData.type === 'tree') {
      this.engine.network.send('HARVEST', {
        unit_ids: selectedIDs,
        target_id: hitObject.userData.id
      });
      return;
    }

    const intersectionPoint = this.raycasterHelper.getIntersectionPoint(this.mouse);
    if (intersectionPoint) {
      const tileX = Math.round(intersectionPoint.x);
      const tileY = Math.round(intersectionPoint.z);

      this.engine.network.send('MOVE', {
        unit_ids: selectedIDs,
        target_x: tileX,
        target_y: tileY
      });
    }
  }

  // Interfacce esterne richieste dai pulsanti dell'HTML o dal server tick
  public triggerBuild(buildingType: string) {
    this.buildManager.triggerBuild(buildingType, this.selectionManager.getSelectedIDs());
  }

  public refreshSelectionUI() {
    this.selectionManager.refreshSelectionUI();
  }
}