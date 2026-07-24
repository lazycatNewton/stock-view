package schema

import (
	"fmt"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Sector struct {
	ent.Schema
}

func (Sector) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(64).
			Comment("Globally unique sector name"),
		field.Int("parent_id").
			Optional().
			Nillable().
			Comment("Parent sector ID; null for level-1 sectors"),
		field.Int("level").
			Validate(func(level int) error {
				if level < 1 || level > 2 {
					return fmt.Errorf("sector level must be between 1 and 2")
				}
				return nil
			}).
			Comment("Sector tree level; allowed values are 1 and 2"),
		field.Int("sort_order").
			Default(0).
			Comment("Display order among sibling sectors"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (Sector) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("parent", Sector.Type).
			Ref("children").
			Unique().
			Field("parent_id"),
		edge.To("children", Sector.Type),
		edge.From("stocks", Stock.Type).
			Ref("sectors"),
	}
}

func (Sector) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").Unique(),
	}
}
