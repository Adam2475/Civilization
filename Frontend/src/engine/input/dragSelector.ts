/*
 * Gestisce gli eventi di trascinamento del mouse su schermo per disegnare il rettangolo CSS di selezione. 
 * Calcola i margini geometrici dell'area selezionata per passarli al SelectionManager.
 */

export class DragSelector {
  private isDragging = false;
  private dragStart = { x: 0, y: 0 };
  private selectionBoxElement: HTMLDivElement | null = null;

  constructor() {
    this.createSelectionBoxElement();
  }

  private createSelectionBoxElement() {
    this.selectionBoxElement = document.createElement('div');
    this.selectionBoxElement.style.position = 'absolute';
    this.selectionBoxElement.style.border = '1px solid #eab308';
    this.selectionBoxElement.style.backgroundColor = 'rgba(234, 179, 8, 0.15)';
    this.selectionBoxElement.style.pointerEvents = 'none';
    this.selectionBoxElement.style.display = 'none';
    this.selectionBoxElement.style.zIndex = '999';
    document.body.appendChild(this.selectionBoxElement);
  }

  public getIsDragging(): boolean {
    return this.isDragging;
  }

  public startDrag(clientX: number, clientY: number) {
    this.isDragging = true;
    this.dragStart.x = clientX;
    this.dragStart.y = clientY;

    if (this.selectionBoxElement) {
      this.selectionBoxElement.style.left = `${clientX}px`;
      this.selectionBoxElement.style.top = `${clientY}px`;
      this.selectionBoxElement.style.width = '0px';
      this.selectionBoxElement.style.height = '0px';
      this.selectionBoxElement.style.display = 'block';
    }
  }

  public updateDrag(clientX: number, clientY: number) {
    if (!this.isDragging || !this.selectionBoxElement) return;

    const left = Math.min(this.dragStart.x, clientX);
    const top = Math.min(this.dragStart.y, clientY);
    const width = Math.abs(this.dragStart.x - clientX);
    const height = Math.abs(this.dragStart.y - clientY);

    this.selectionBoxElement.style.left = `${left}px`;
    this.selectionBoxElement.style.top = `${top}px`;
    this.selectionBoxElement.style.width = `${width}px`;
    this.selectionBoxElement.style.height = `${height}px`;
  }

  public endDrag() {
    this.isDragging = false;
    if (this.selectionBoxElement) {
      this.selectionBoxElement.style.display = 'none';
    }
  }

  public getDragDistance(clientX: number, clientY: number): number {
    return Math.hypot(clientX - this.dragStart.x, clientY - this.dragStart.y);
  }

  public getSelectionRect(endX: number, endY: number) {
    return {
      left: Math.min(this.dragStart.x, endX),
      top: Math.min(this.dragStart.y, endY),
      right: Math.max(this.dragStart.x, endX),
      bottom: Math.max(this.dragStart.y, endY),
    };
  }
}