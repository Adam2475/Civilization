import { ApplicationConfig, provideZoneChangeDetection } from '@angular/core';

export const appConfig: ApplicationConfig = {
  providers: [
    // Coalescing degli eventi per evitare ricalcoli inutili della UI durante i movimenti rapidi del mouse nel 3D
    provideZoneChangeDetection({ eventCoalescing: true })
  ]
};