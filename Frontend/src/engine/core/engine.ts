import * as THREE from 'three';
import { NetworkManager, GameTickPayload, EntityNetwork } from './network';
import { MapRenderer } from '../entities/mapRenderer';
import { UnitRenderer } from '../entities/unitRenderer';
import { AssetLoader } from './assetLoader'; // <-- RIGA AGGIUNTA

export class GameEngine {
  public scene!: THREE.Scene;
  public camera!: THREE.OrthographicCamera;
  public renderer!: THREE.WebGLRenderer;
  public network!: NetworkManager;
  
  public mapRenderer!: MapRenderer;
  public unitRenderer!: UnitRenderer;

  private cameraSpeed = 0.3;
  private keysPressed: { [key: string]: boolean } = {};

  // Parametri di focus per la gestione del movimento relativo alla rotazione
  private cameraTarget = new THREE.Vector3(0, 0, 0);
  private cameraAngle = -Math.PI / 4; // Angolazione isometrica di partenza

  // Memorizzazione dello stato di rete di ciascuna entità per lettura in tempo reale
  public entitiesState: Map<number, EntityNetwork> = new Map();

  public assetLoader!: AssetLoader;

  constructor(assetLoader: AssetLoader) {
    this.assetLoader = assetLoader;
    this.initThree();
    this.initLights();
    this.initCameraControls();
    
    // Passaggio dell'assetLoader alle classi di rendering
    this.mapRenderer = new MapRenderer(this.scene, this.assetLoader);
    this.unitRenderer = new UnitRenderer(this.scene, this.assetLoader);

    this.network = new NetworkManager(
      (tickData) => this.onServerTick(tickData),
      (initData) => this.onServerInit(initData)
    );

    this.animate();
    
    window.addEventListener('resize', () => this.onWindowResize());
  }

  private initThree() {
    const container = document.getElementById('canvas-container');
    if (!container) throw new Error("Contenitore canvas non trovato!");

    this.scene = new THREE.Scene();
    this.scene.background = new THREE.Color(0x0f172a);

    const aspect = window.innerWidth / window.innerHeight;
    const frustumSize = 15; // wider zoomed-out view

    this.camera = new THREE.OrthographicCamera(
      -frustumSize * aspect, frustumSize * aspect,
      frustumSize, -frustumSize,
      0.1, 1000
    );

    this.camera.position.set(20, 20, 20);
    this.camera.lookAt(this.cameraTarget);

    this.renderer = new THREE.WebGLRenderer({ antialias: true });
    this.renderer.setSize(window.innerWidth, window.innerHeight);
    this.renderer.shadowMap.enabled = true;
    this.renderer.shadowMap.type = THREE.PCFSoftShadowMap;

    container.appendChild(this.renderer.domElement);
  }

  private initLights() {
    const ambientLight = new THREE.AmbientLight(0xffffff, 0.4);
    this.scene.add(ambientLight);

    const dirLight = new THREE.DirectionalLight(0xffffff, 0.8);
    dirLight.position.set(10, 20, 15);
    dirLight.castShadow = true;
    dirLight.shadow.mapSize.width = 2048;
    dirLight.shadow.mapSize.height = 2048;
    dirLight.shadow.camera.near = 0.5;
    dirLight.shadow.camera.far = 50;

    const d = 20;
    dirLight.shadow.camera.left = -d;
    dirLight.shadow.camera.right = d;
    dirLight.shadow.camera.top = d;
    dirLight.shadow.camera.bottom = -d;

    this.scene.add(dirLight);
  }

  private initCameraControls() {
    window.addEventListener('keydown', (e) => {
      this.keysPressed[e.key.toLowerCase()] = true;
    });
    window.addEventListener('keyup', (e) => {
      this.keysPressed[e.key.toLowerCase()] = false;
    });
  }

private onServerInit(data: any) {
    console.log("Inizializzazione mappa ricevuta:", data);
    
    // Estraiamo il payload (supportando sia se arriva già spacchettato sia se è nel formato ServerResponse)
    const payload = data.payload || data;
    
    if (!payload || !payload.sector) {
      console.error("Dati del settore non trovati nel pacchetto di init:", data);
      return;
    }

    const sectorX = payload.sector.x_offset;
    const sectorY = payload.sector.y_offset;
    const size = payload.sector.size;

    const centerX = sectorX + size / 2;
    const centerZ = sectorY + size / 2;

    this.focusCameraOn(centerX, centerZ);

    // Inizializza o disegna il terreno basandoti sui dati del settore
    if (this.mapRenderer && typeof (this.mapRenderer as any).initMap === 'function') {
      (this.mapRenderer as any).initMap(payload.sector);
    }
  }

  public focusCameraOn(x: number, z: number) {
    this.cameraTarget.set(x, 0, z);
    this.updateCameraTransform();
  }

  private updateCameraMovement() {
    // Input standard: WASD per scorrimento schermo, QE per la rotazione
    const moveX = (this.keysPressed['d'] ? 1 : 0) - (this.keysPressed['a'] ? 1 : 0); // Destra / Sinistra
    const moveZ = (this.keysPressed['w'] ? 1 : 0) - (this.keysPressed['s'] ? 1 : 0); // Avanti / Indietro

    if (this.keysPressed['q']) {
      this.cameraAngle -= 0.03;
    }
    if (this.keysPressed['e']) {
      this.cameraAngle += 0.03;
    }

    if (moveX !== 0 || moveZ !== 0) {
      // Otteniamo la direzione forward locale della camera (asse Z negativo) proiettata nel mondo
      const forward = new THREE.Vector3(0, 0, -1).applyQuaternion(this.camera.quaternion);
      // Otteniamo la direzione destra locale della camera (asse X positivo) proiettata nel mondo
      const right = new THREE.Vector3(1, 0, 0).applyQuaternion(this.camera.quaternion);
      
      // Blocchiamo il movimento sul piano orizzontale (azzerando l'asse Y)
      forward.y = 0;
      right.y = 0;
      
      // Normalizziamo per evitare che movimenti diagonali modifichino la velocità complessiva
      forward.normalize();
      right.normalize();

      // Applichiamo lo spostamento relativo alla telecamera
      this.cameraTarget.addScaledVector(right, moveX * this.cameraSpeed);
      this.cameraTarget.addScaledVector(forward, moveZ * this.cameraSpeed);
    }

    this.updateCameraTransform();
  }

  private updateCameraTransform() {
    const radius = 21.21;
    const height = 15;

    this.camera.position.x = this.cameraTarget.x + Math.cos(this.cameraAngle) * radius;
    this.camera.position.y = this.cameraTarget.y + height;
    this.camera.position.z = this.cameraTarget.z + Math.sin(this.cameraAngle) * radius;
    this.camera.lookAt(this.cameraTarget);
  }

  private onServerTick(data: GameTickPayload) {
    // Sincronizza lo stato logico locale di ciascuna entità
    this.entitiesState.clear();
    for (const ent of data.entities) {
      this.entitiesState.set(ent.id, ent);
    }

    this.mapRenderer.update(data.entities);
    this.unitRenderer.update(data.entities);

    // Aggiorna dinamicamente le informazioni della selezione attiva tramite cast ad any
    if ((window as any).gameInput) {
      (window as any).gameInput.refreshSelectionUI();
    }
  }

  private onWindowResize() {
    const aspect = window.innerWidth / window.innerHeight;
    const frustumSize = 15;

    this.camera.left = -frustumSize * aspect;
    this.camera.right = frustumSize * aspect;
    this.camera.top = frustumSize;
    this.camera.bottom = -frustumSize;
    
    this.camera.updateProjectionMatrix();
    this.renderer.setSize(window.innerWidth, window.innerHeight);
  }

  private animate() {
    requestAnimationFrame(() => this.animate());

    this.updateCameraMovement();
    this.unitRenderer.interpolatePositions();

    this.renderer.render(this.scene, this.camera);
  }
}