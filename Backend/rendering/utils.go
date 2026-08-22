package rendering

import (
	"backend/models"
	"bytes"
	"text/template"
)

func EntityTypeToString(entityType models.EntityType) string {
	switch entityType {
	case models.TypePlayer:
		return "player"
	case models.TypeTree:
		return "tree"
	case models.TypeRock:
		return "rock"
	case models.TypeVillager:
		return "villager"
	default:
		return "unknown"
	}
}

func RenderToStringDirect(tmpl *template.Template, templateName string, data interface{}) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, templateName, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func ExtractEntitiesForRenderer(gameState *models.Game) []map[string]any {
	out := make([]map[string]any, 0)

	for y := 0; y < gameState.WorldMap.Height; y++ {
		for x := 0; x < gameState.WorldMap.Width; x++ {
			cell := gameState.WorldMap.Tiles[y][x]
			if cell.Entity == nil {
				continue
			}

			e := cell.Entity
			out = append(out, map[string]any{
				"id":        e.ID,
				"owner_id":  e.OwnerID,
				"type":      EntityTypeToString(e.Type),
				"state":     "idle",
				"current_x": x,
				"current_y": y,
				"target_x":  x,
				"target_y":  y,
				"speed":     1,
				"health":    100,
			})
		}
	}

	return out
}
