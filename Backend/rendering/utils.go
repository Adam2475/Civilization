package rendering

import (
	"backend/models"
	"bytes"
	"text/template"
)

func RenderToStringDirect(tmpl *template.Template, templateName string, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, templateName, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func ExtractEntitiesForRenderer(gameState *models.Game) []map[string]any {
	out := make([]map[string]any, 0)

	// Estrai i Villager attivi
	for _, v := range gameState.Villagers {
		out = append(out, map[string]any{
			"id":            v.ID,
			"owner_id":      v.OwnerID,
			"type":          "villager",
			"state":         string(v.State),
			"current_x":     v.X,
			"current_y":     v.Y,
			"target_x":      v.TargetX,
			"target_y":      v.TargetY,
			"speed":         v.Speed,
			"health":        v.Health,
			"carrying_type": string(v.CarryingType),
			"carrying_qty":  v.CarryingQty,
			"max_carrying":  v.MaxCarrying,
			"gender":        string(v.Gender),
		})
	}

	// Estrai gli Edifici attivi
	for _, b := range gameState.Buildings {
		out = append(out, map[string]any{
			"id":        b.ID,
			"owner_id":  b.OwnerID,
			"type":      string(b.Type),
			"state":     "completed",
			"current_x": float32(b.X),
			"current_y": float32(b.Y),
			"target_x":  b.X,
			"target_y":  b.Y,
			"health":    b.Health,
		})
	}

	// Estrai le Risorse attive
	for _, r := range gameState.Resources {
		out = append(out, map[string]any{
			"id":        r.ID,
			"owner_id":  0,
			"type":      string(r.Type),
			"state":     "intact",
			"current_x": float32(r.X),
			"current_y": float32(r.Y),
			"target_x":  r.X,
			"target_y":  r.Y,
			"health":    r.Amount,
		})
	}

	return out
}