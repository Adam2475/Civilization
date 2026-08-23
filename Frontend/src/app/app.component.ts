import { Component, AfterViewInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { GameEngine } from '../engine/core/engine';
import { AssetLoader } from '../engine/core/assetLoader';
import { GameStateService } from './services/game-state.service';
import { HudComponent } from './components/hud/hud.component';
import { DashboardComponent } from './components/dashboard/dashboard.component';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, HudComponent, DashboardComponent],
  template: `
    <!-- Renderizzatore 3D di gioco -->
    <div id="canvas-container"></div>

    <!-- UI Overlay Reattiva -->
    <div id="ui-layer" class="pointer-events-none absolute inset-0 flex flex-col justify-between p-4 z-20">
      
      <!-- Pannello Risorse in alto -->
      <app-hud class="w-full"></app-hud>

      <div class="flex justify-between items-end w-full">
        <!-- Pannello Statistiche e Selezione in basso a sinistra -->
        <app-dashboard></app-dashboard>

        <!-- Pannello Menu Azioni (Visibile solo con lavoratori selezionati) -->
        <div *ngIf="hasVillagerSelected()" class="pointer-events-auto bg-slate-900/95 border border-slate-800 rounded-lg p-4 w-96 h-44 shadow-2xl">
          <h3 class="text-sm font-bold border-b border-slate-800 pb-1 mb-2 text-yellow-500">COSTRUISCI</h3>
          <div class="grid grid-cols-2 gap-2 text-center text-xs mt-3">
            <button class="bg-slate-800 hover:bg-slate-700 active:bg-slate-600 border border-slate-700 rounded py-2 transition" 
                    (click)="triggerBuild('house')">
              Casa <br><span class="text-[10px] text-yellow-600 font-bold">30 Legno</span>
            </button>
            <button class="bg-slate-800 hover:bg-slate-700 active:bg-slate-600 border border-slate-700 rounded py-2 transition" 
                    (click)="triggerBuild('storage')">
              Deposito <br><span class="text-[10px] text-yellow-600 font-bold">100 Legno</span>
            </button>
          </div>
        </div>
      </div>

    </div>
  `
})
export class AppComponent implements AfterViewInit {
  public gameState = inject(GameStateService);

  async ngAfterViewInit() {
    console.log("Inizializzazione Age of Poly...");

    const assetLoader = new AssetLoader();
    try {
      await assetLoader.loadAll();
      console.log("Modelli 3D caricati correttamente.");

      const engine = new GameEngine(assetLoader);
      
      // Aggancia l'engine e espone la referenza ad Angular
      this.gameState.setEngine(engine);
      (engine as any).angularBridge = this.gameState;
      (window as any).gameInput = (engine as any).inputHandler; // Per retrocompatibilità globale dei bottoni
    } catch (err) {
      console.error("Inizializzazione fallita:", err);
    }
  }

  public hasVillagerSelected(): boolean {
    return this.gameState.selectedUnits().some(u => u.type === 'villager');
  }

  public triggerBuild(buildingType: string) {
    const engine = this.gameState.getEngine();
    if (engine && (engine as any).inputHandler) {
      (engine as any).inputHandler.triggerBuild(buildingType);
    }
  }
}