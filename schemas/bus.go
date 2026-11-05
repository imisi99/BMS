package schemas

type Bus struct {
	ID string
}

type CreateBus struct {
	Capacity int
	License  string
}
