import { Component, ElementRef, Input, ViewChild, AfterViewInit, OnChanges, SimpleChanges, inject } from '@angular/core';
import * as THREE from 'three';
import { GameStateService } from '../../services/game-state.service';

@Component({
  selector: 'app-unit-preview',
  standalone: true,
  template: `
    <div class="relative w-28 h-28 bg-slate-950 border border-slate-800 rounded overflow-hidden">
      <canvas #previewCanvas 
              class="w-full h-full cursor-grab active:cursor-grabbing"
              (mousedown)="onMouseDown($event)">
      </canvas>
    </div>
  `
})
export class UnitPreviewComponent implements AfterViewInit, OnChanges {
  @ViewChild('previewCanvas') canvasRef!: ElementRef<HTMLCanvasElement>;
  
  @Input() unitType!: string;
  @Input() gender!: string;

  private gameState = inject(GameStateService);
  private renderer!: THREE.WebGLRenderer;
  private scene!: THREE.Scene;
  private camera!: THREE.PerspectiveCamera;
  private currentModel: THREE.Object3D | null = null;

  private isDragging = false;
  private previousMouseX = 0;

  ngAfterViewInit() {
    this.initMiniScene();
    this.loadPreviewModel();
    this.animate();
  }

  ngOnChanges(changes: SimpleChanges) {
    if ((changes['unitType'] || changes['gender']) && this.scene) {
      this.loadPreviewModel();
    }
  }

  private initMiniScene() {
    const canvas = this.canvasRef.nativeElement;
    this.scene = new THREE.Scene();
    this.scene.background = new THREE.Color(0x020617);

    this.camera = new THREE.PerspectiveCamera(45, 1, 0.1, 10);
    this.camera.position.set(0, 1.0, 2.2);
    this.camera.lookAt(0, 0.45, 0);

    const ambientLight = new THREE.AmbientLight(0xffffff, 0.8);
    const dirLight = new THREE.DirectionalLight(0xffffff, 1.0);
    dirLight.position.set(2, 4, 3);
    this.scene.add(ambientLight, dirLight);

    this.renderer = new THREE.WebGLRenderer({ canvas, antialias: true });
    this.renderer.setSize(112, 112); // Dimensioni fisse del riquadro dell'anteprima
  }

  private loadPreviewModel() {
    if (this.currentModel) {
      this.scene.remove(this.currentModel);
    }

    let key = this.unitType;
    if (this.unitType === 'villager') {
      key = this.gender === 'f' ? 'villagerFemale' : 'villagerMale';
    }

    const loader = this.gameState.getAssetLoader();
    this.currentModel = loader.getClone(key);
    this.currentModel.position.set(0, 0, 0);
    this.scene.add(this.currentModel);
  }

  public onMouseDown(event: MouseEvent) {
    this.isDragging = true;
    this.previousMouseX = event.clientX;

    const onMouseMove = (moveEvent: MouseEvent) => {
      if (!this.isDragging || !this.currentModel) return;
      const deltaX = moveEvent.clientX - this.previousMouseX;
      this.currentModel.rotation.y += deltaX * 0.01;
      this.previousMouseX = moveEvent.clientX;
    };

    const onMouseUp = () => {
      this.isDragging = false;
      window.removeEventListener('mousemove', onMouseMove);
      window.removeEventListener('mouseup', onMouseUp);
    };

    window.addEventListener('mousemove', onMouseMove);
    window.addEventListener('mouseup', onMouseUp);
  }

  private animate() {
    requestAnimationFrame(() => this.animate());
    if (!this.isDragging && this.currentModel) {
      this.currentModel.rotation.y += 0.005; // Rotazione lenta automatica
    }
    this.renderer.render(this.scene, this.camera);
  }
}