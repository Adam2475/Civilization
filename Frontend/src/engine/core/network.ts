export interface EntityNetwork {
  id: number;
  owner_id: number;
  type: string;
  state: string;
  current_x: number;
  current_y: number;
  target_x: number;
  target_y: number;
  speed: number;
  health: number;
  carrying_type?: string;
  carrying_qty?: number;
  max_carrying?: number;
  gender?: string;
}

export interface GameTickPayload {
  tick: number;
  entities: EntityNetwork[];
}

export interface Envelope {
  type: string;
  payload: any;
}

export class NetworkManager {
  private socket!: WebSocket;
  private onTickCallback?: (data: GameTickPayload) => void;
  private onInitCallback?: (data: any) => void;

  constructor(
    onTick?: (data: GameTickPayload) => void,
    onInit?: (data: any) => void
  ) {
    this.onTickCallback = onTick;
    this.onInitCallback = onInit;
    this.connect();
  }

  private connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    let host = window.location.host;

    // Se stiamo lavorando direttamente sulla porta 4200, indirizziamo il websocket alla 8080 del backend
    if (host.includes(':4200')) {
      host = host.replace(':4200', ':8080');
    }

    const wsUrl = `${protocol}//${host}/ws`;

    console.log(`Connessione in corso al server di gioco: ${wsUrl}`);
    this.socket = new WebSocket(wsUrl);

    this.socket.onopen = () => {
      console.log('Connessione WebSocket stabilita con successo.');
    };

    this.socket.onmessage = (event) => {
      try {
        const envelope: Envelope = JSON.parse(event.data);
        this.handleMessage(envelope);
      } catch (err) {
        console.error('Errore nel parsing del messaggio di rete:', err);
      }
    };

    this.socket.onerror = (error) => {
      console.error('Errore di connessione WebSocket:', error);
    };

    this.socket.onclose = () => {
      console.warn('Connessione persa. Tentativo di riconnessione tra 3 secondi...');
      setTimeout(() => this.connect(), 3000);
    };
  }

  private handleMessage(envelope: Envelope) {
    switch (envelope.type) {
      case 'GAME_TICK':
        if (this.onTickCallback) {
          this.onTickCallback(envelope.payload as GameTickPayload);
        }
        break;

      case 'HUD_UPDATE':
        const { target_id, html } = envelope.payload;
        const targetElement = document.getElementById(target_id);
        if (targetElement) {
          targetElement.innerHTML = html;
        }
        break;

      case 'INIT_MAP':
        if (this.onInitCallback) {
          this.onInitCallback(envelope.payload);
        }
        break;

      case 'RESOURCES_UPDATE': {
        const { wood, food, gold, stone } = envelope.payload;
        const updateCounter = (id: string, val: number) => {
          const el = document.getElementById(id);
          if (el) {
            const span = el.querySelector('span');
            if (span) {
              span.textContent = val.toString();
            } else {
              el.textContent = val.toString();
            }
          }
        };
        updateCounter('wood-counter', wood);
        updateCounter('wood', wood);
        updateCounter('food-counter', food);
        updateCounter('food', food);
        updateCounter('gold-counter', gold);
        updateCounter('gold', gold);
        updateCounter('stone-counter', stone);
        updateCounter('stone', stone);
        break;
      }

      default:
        break;
    }
  }

  public send(type: string, payload: any) {
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify({ type, payload }));
    } else {
      console.warn('Impossibile inviare messaggio, socket non pronto:', type);
    }
  }
}