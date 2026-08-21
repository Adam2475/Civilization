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
    const intersects = this.raycaster.intersectObjects(this.engine.scene.children);
    if (intersects.length > 0) {
      return intersects[0].object;
    }
    return null;
  }
}