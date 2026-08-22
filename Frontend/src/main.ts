import { GameEngine } from './core/engine';
import { InputHandler } from './input/inputHandler';
import { AssetLoader } from './core/assetLoader';

document.addEventListener('DOMContentLoaded', async () => {

  console.log("Inizializzazione Age of Poly...");

  const assetLoader = new AssetLoader();
  
  try {
    // Sospende l'inizializzazione del motore grafico finché tutti i modelli non sono caricati
    await assetLoader.loadAll();
    console.log("Tutti i modelli 3D sono stati caricati correttamente.");
  } catch (err) {
    console.error("Inizializzazione interrotta a causa di un errore nel caricamento dei modelli:", err);
    return;
  }

  // Passa il modulo assetLoader all'istanza di GameEngine
  const engine = new GameEngine(assetLoader);
  const input = new InputHandler(engine);

  (window as any).gameInput = input;
});