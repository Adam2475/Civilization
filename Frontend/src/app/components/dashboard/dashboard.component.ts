import { Component, inject, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { GameStateService, SelectedUnit } from '../../services/game-state.service';
import { UnitPreviewComponent } from '../unit-preview/unit-preview.component';

interface GroupedSelection {
  type: string;
  count: number;
  gender?: string;
}

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule, UnitPreviewComponent],
  template: `
    <div class="pointer-events-auto bg-slate-900/95 border border-slate-800 rounded-lg p-4 w-[500px] h-44 shadow-2xl flex items-center justify-between">
      
      <!-- CASO A: NESSUNA UNITA SELEZIONATA -->
      <div *ngIf="selectedUnits().length === 0" class="text-xs text-slate-500 m-auto">
        Nessuna unità o edificio selezionato.
      </div>

      <!-- CASO B: SINGOLA UNITA SELEZIONATA (Anteprima 3D + Statistiche Dettagliate) -->
      <div *ngIf="selectedUnits().length === 1" class="flex items-center space-x-4 w-full h-full">
        <!-- Visualizzatore Kebab 3D -->
        <app-unit-preview [unitType]="singleUnit().type" [gender]="singleUnit().gender || 'm'"></app-unit-preview>
        
        <!-- Tabella Statistiche -->
        <div class="flex-1 text-xs space-y-1 text-slate-400">
          <h4 class="font-bold text-yellow-500 uppercase text-sm border-b border-slate-800 pb-1 mb-2">
            {{ singleUnit().type === 'villager' ? 'Villager (' + (singleUnit().gender === 'f' ? 'F' : 'M') + ')' : singleUnit().type }}
          </h4>
          <p>Azione: <span class="text-yellow-400 font-bold uppercase">{{ singleUnit().state }}</span></p>
          <p>HP: <span class="text-emerald-400">{{ singleUnit().health }}/{{ singleUnit().maxHealth }}</span></p>
          
          <div class="grid grid-cols-2 gap-1 text-[10px] mt-2 pt-1 border-t border-slate-800/80">
            <p>⚔️ ATTACCO: <span class="text-white">{{ singleUnit().attack }}</span></p>
            <p>🛡️ ARMatura: <span class="text-white">{{ singleUnit().armor }}</span></p>
            <p>🏃 VELOCITA: <span class="text-white">{{ singleUnit().speed }}</span></p>
            <p *ngIf="singleUnit().range">🎯 GITTATA: <span class="text-white">{{ singleUnit().range }}</span></p>
          </div>

          <!-- Dettagli zaino per lavoratori -->
          <div *ngIf="singleUnit().type === 'villager' && (singleUnit().carryingQty || 0) > 0" class="mt-2 text-xs text-yellow-500">
            Carico: <span class="text-white">{{ singleUnit().carryingQty }}/{{ singleUnit().maxCarrying }} {{ singleUnit().carryingType | uppercase }}</span>
          </div>
        </div>
      </div>

      <!-- CASO C: SELEZIONE MULTIPLA (Conteggio di Gruppo) -->
      <div *ngIf="selectedUnits().length > 1" class="w-full h-full flex flex-col justify-between">
        <h4 class="text-xs font-bold text-yellow-500 border-b border-slate-800 pb-1 mb-2">SELEZIONE MULTIPLA</h4>
        <div class="flex flex-wrap gap-3 overflow-y-auto max-h-24">
          <div *ngFor="let group of groupedUnits()" class="flex items-center space-x-2 bg-slate-950 px-3 py-1.5 rounded border border-slate-800">
            <span class="text-lg">{{ group.type === 'villager' ? '🧑' : '🏢' }}</span>
            <span class="text-xs text-slate-300 font-bold uppercase">{{ group.type }}:</span>
            <span class="text-xs text-yellow-400 font-bold">x{{ group.count }}</span>
          </div>
        </div>
        <div class="text-[10px] text-slate-500 pt-1">
          Unità totali selezionate: {{ selectedUnits().length }}
        </div>
      </div>

    </div>
  `
})
export class DashboardComponent {
  public gameState = inject(GameStateService);
  public selectedUnits = this.gameState.selectedUnits;

  // Calcola reattivamente l'oggetto singolo selezionato per la visualizzazione delle specifiche
  public singleUnit = computed(() => this.selectedUnits()[0]);

  // Raggruppa la selezione multipla per tipo (es: 3 villager, 2 soldati)
  public groupedUnits = computed(() => {
    const counts: { [key: string]: GroupedSelection } = {};
    for (const unit of this.selectedUnits()) {
      if (!counts[unit.type]) {
        counts[unit.type] = { type: unit.type, count: 0 };
      }
      counts[unit.type].count++;
    }
    return Object.values(counts);
  });
}