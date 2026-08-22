/*
 * Gestisce unicamente i calcoli a basso livello di proiezione 3D di Three.js. Traduce le coordinate bidimensionali 
 * del mouse in punti nello spazio tridimensionale (sul piano di terra) o identifica la prima mesh intersecata.
 */

import * as THREE from 'three';
import { GameEngine } from '../core/engine';

export class RaycasterHelper {
  private engine: GameEngine;
  private raycaster = new THREE.Raycaster();
  private groundPlane = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0);

  constructor(engine: GameEngine) {
    this.engine = engine;
  }

  public getIntersectionPoint(mouse: THREE.Vector2): THREE.Vector3 | null {
    this.raycaster.setFromCamera(mouse, this.engine.camera);
    const intersectionPoint = new THREE.Vector3();
    if (this.raycaster.ray.intersectPlane(this.groundPlane, intersectionPoint)) {
      return intersectionPoint;
    }
    return null;
  }

  public getFirstIntersectedObject(mouse: THREE.Vector2): THREE.Object3D | null {
    this.raycaster.setFromCamera(mouse, this.engine.camera);
    // Rileva tutte le intersezioni lungo il raggio
    const intersects = this.raycaster.intersectObjects(this.engine.scene.children, true);
    
    // Scorre le intersezioni in ordine di distanza (dalla più vicina alla più lontana)
    for (const hit of intersects) {
      let obj: THREE.Object3D | null = hit.object;
      
      // Risale la gerarchia del singolo oggetto per verificare se è un'entità di gioco
      while (obj && obj !== this.engine.scene) {
        if (obj.userData && obj.userData.id !== undefined) {
          return obj; // Ritorna l'entità corretta non appena la trova
        }
        obj = obj.parent;
      }
    }
    
    // Ritorna null solo se nessuna delle intersezioni corrisponde a un'entità di gioco
    return null;
  }
}