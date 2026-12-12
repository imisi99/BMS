package schemas

type Bus struct {
	ID string `json:"id"`
}

type CreateBus struct {
	Capacity int    `json:"capacity" binding:"required,min=1"`
	License  string `json:"license" binding:"required"`
}

type DeleteBus struct {
	BusID string `json:"busid" binding:"required"`
}

type BusView struct {
	ID       string `json:"id"`
	Capacity int    `json:"capacity"`
	License  string `json:"license"`
}
