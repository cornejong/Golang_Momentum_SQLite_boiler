package shared

type PolymorphicEntity interface {
	GetID() string
	GetEntityType() string
}

type polymorphicEntity struct {
	ID         string
	EntityType string
}

func (e *polymorphicEntity) GetID() string {
	return e.ID
}

func (e *polymorphicEntity) GetEntityType() string {
	return e.EntityType
}

func NewPolymorphicEntity(entityType, id string) PolymorphicEntity {
	return &polymorphicEntity{
		ID:         id,
		EntityType: entityType,
	}
}
