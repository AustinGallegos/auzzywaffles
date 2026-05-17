package routes

const (
	defaultSideAColor = "#3b82f6"
	defaultSideBColor = "#ef4444"
)

func fallbackColor(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
