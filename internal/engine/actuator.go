package engine

type SimActuator struct{}

func (SimActuator) Start(id string) error {
	return nil
}

func (SimActuator) Stop(id string) error {
	return nil
}

func (SimActuator) SetSpeed(id string, rpm int) error {
	return nil
}
