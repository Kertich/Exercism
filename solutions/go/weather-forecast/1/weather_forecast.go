// Package weather provides tools to forecast the current weather conditions
// of various cities in Goblinocus.
package weather

var (
	// CurrentCondition represents the current weather condition for a city.
	CurrentCondition string
	// CurrentLocation represents the city for which the weather is being forecast.
	CurrentLocation  string
)
// Forecast returns a formatted string describing the current weather condition
// for the given city.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
