import { Injectable, signal } from '@angular/core';
import { GameEngine } from '../../engine/core/engine';
import { AssetLoader } from '../../engine/core/assetLoader';

export interface SelectedUnit {
    id: number;
    type: string;
    state: string;
    health: number;
    maxHealth: number;
    carryingType?: string;
    carryingQty?: number;
    maxCarrying?: number;
    gender?: string;

    // Statistiche RTS
    attack: number;
    armor: number;
    speed: number;
    range?: number;
}

@Injectable({
    providedIn: 'root'
})
export class GameStateService {
    // Signals per le risorse (HUD)
    public wood = signal<number>(200);
    public food = signal<number>(200);
    public gold = signal<number>(100);
    public stone = signal<number>(0);

    // Signal per le unità selezionate (Dashboard)
    public selectedUnits = signal<SelectedUnit[]>([]);

    private engine!: GameEngine;

    public setEngine(engine: GameEngine) {
        this.engine = engine;
    }

    public getEngine(): GameEngine {
        return this.engine;
    }

    public getAssetLoader(): AssetLoader {
        return this.engine.assetLoader;
    }
}
