package geo

type Calculator struct{}

func New() *Calculator { return &Calculator{} }

func (Calculator) HaversineMeters(lat1, lon1, lat2, lon2 float64) int {
	return HaversineMeters(lat1, lon1, lat2, lon2)
}
