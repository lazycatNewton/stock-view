package schema

import (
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
			Comment("Sector name; unique within its classification"),
		field.Enum("type").
			Values("industry", "notion").
			Default("industry").
			Comment("Sector classification: industry or notion"),
	}
}

func (Sector) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("stocks", Stock.Type).
			Ref("sectors"),
	}
}

func (Sector) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name", "type").Unique(),
	}
}
