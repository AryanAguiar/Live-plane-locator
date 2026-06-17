package models

type Plane struct {
	Icao24    string  `json:"icao24"`
	Callsign  string  `json:"callsign"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Alt       float64 `json:"alt"`
	Speed     float64 `json:"speed"`
	Heading   float64 `json:"heading"`
	Country   string  `json:"country"`
	Timestamp int64   `json:"recorded_at"`
}

// type PlaneState struct {
// 	Icao24        string   `json:"icao24"`
// 	Callsign      string   `json:"callsign"`
// 	OriginCountry string   `json:"country"`
// 	TimePosition  *int64   `json:"time_position"`
// 	LastContact   int64    `json:"last_contact"`
// 	Longitude     *float64 `json:"longitude"`
// 	Latitude      *float64 `json:"latitude"`
// 	BaroAltitude  *float64 `json:"baro_altitude"`
// 	OnGround      bool     `json:"on_ground"`
// 	Velocity      *float64 `json:"velocity"`
// 	TrueTrack     *float64 `json:"true_track"`
// 	VerticalRate  *float64 `json:"vertical_rate"`
// 	Sensors       []int64  `json:"sensors"`
// 	GeoAltitude   *float64 `json:"geo_altitude"`
// }
