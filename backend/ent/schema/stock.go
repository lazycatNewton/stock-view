package schema

import (
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Stock struct {
	ent.Schema
}

func (Stock) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").
			NotEmpty().
			MaxLen(6).
			Match(regexp.MustCompile(`^[0-9]{6}$`)).
			Comment("A-share 6-digit stock code"),
		field.String("name").
			NotEmpty().
			MaxLen(64).
			Comment("Stock display name"),
		field.Enum("market").
			Values("SH", "SZ", "BJ").
			Comment("A-share market: Shanghai, Shenzhen, or Beijing"),
		field.Enum("status").
			Values("active", "inactive").
			Default("active").
			Comment("Business availability; inactive stocks are retained"),
		field.Bool("hidden").
			Default(false).
			Comment("Whether the stock is hidden from default views"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (Stock) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sectors", Sector.Type).
			StorageKey(edge.Table("stock_sectors"), edge.Columns("stock_id", "sector_id")),
	}
}

func (Stock) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("market", "code").Unique(),
	}
}
