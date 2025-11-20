package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type OrderItem struct {
	ent.Schema
}

func (OrderItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int("quantity").Positive(),
		field.Float("unit_price").Positive(),
		field.Float("subtotal").Positive(),
	}
}

func (OrderItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("order", Order.Type).Ref("items").Unique().Required(),
		edge.From("product", Product.Type).Ref("order_items").Unique().Required(),
	}
}
