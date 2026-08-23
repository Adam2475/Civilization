import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { GameStateService } from '../../services/game-state.service';

@Component({
  selector: 'app-hud',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="pointer-events-auto flex items-center justify-between w-full bg-slate-900/90 border border-slate-800 rounded px-6 py-2 shadow-2xl">
      <!-- Sezione Risorse -->
      <div class="flex items-center space-x-8 text-xs font-bold tracking-wider">
        <div class="flex items-center space-x-2">
          <span class="text-lg">🪵</span>
          <span class="text-slate-400">LEGNO:</span>
          <span class="text-white bg-slate-950 px-2 py-0.5 rounded border border-slate-800 min-w-[50px] text-center">
            {{ gameState.wood() }}
          </span>
        </div>
        <div class="flex items-center space-x-2">
          <span class="text-lg">🌾</span>
          <span class="text-slate-400">CIBO:</span>
          <span class="text-white bg-slate-950 px-2 py-0.5 rounded border border-slate-800 min-w-[50px] text-center">
            {{ gameState.food() }}
          </span>
        </div>
        <div class="flex items-center space-x-2">
          <span class="text-lg">🪙</span>
          <span class="text-slate-400">ORO:</span>
          <span class="text-white bg-slate-950 px-2 py-0.5 rounded border border-slate-800 min-w-[50px] text-center">
            {{ gameState.gold() }}
          </span>
        </div>
        <div class="flex items-center space-x-2">
          <span class="text-lg">🪨</span>
          <span class="text-slate-400">PIETRA:</span>
          <span class="text-white bg-slate-950 px-2 py-0.5 rounded border border-slate-800 min-w-[50px] text-center">
            {{ gameState.stone() }}
          </span>
        </div>
      </div>

      <!-- Pulsante Logout -->
      <div>
        <button (click)="logout()" class="bg-red-950/80 hover:bg-red-900 border border-red-800 text-red-200 text-xs font-bold px-4 py-1.5 rounded transition active:scale-95">
          LOGOUT
        </button>
      </div>
    </div>
  `
})
export class HudComponent {
  public gameState = inject(GameStateService);

  public logout() {
    console.log("Esecuzione del Logout (Placeholder)...");
  }
}