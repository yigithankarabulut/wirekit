// Package mongox provides MongoDB helper functions.
package mongox

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Utils provides MongoDB utility functions.
type Utils struct{}

// ToObjectID converts a string to ObjectID.
func (Utils) ToObjectID(id string) primitive.ObjectID {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return primitive.NilObjectID
	}
	return objectID
}

// ToObjectIDs converts a string slice to ObjectID slice.
func (u Utils) ToObjectIDs(ids []string) []primitive.ObjectID {
	result := make([]primitive.ObjectID, len(ids))
	for i, id := range ids {
		result[i] = u.ToObjectID(id)
	}
	return result
}

// ToHex converts an ObjectID to hex string.
func (Utils) ToHex(id primitive.ObjectID) string {
	return id.Hex()
}

// ToHexList converts ObjectID slice to string slice.
func (Utils) ToHexList(ids []primitive.ObjectID) []string {
	result := make([]string, len(ids))
	for i, id := range ids {
		result[i] = id.Hex()
	}
	return result
}

// IsValidObjectID checks if a string is a valid ObjectID.
func (Utils) IsValidObjectID(id string) bool {
	_, err := primitive.ObjectIDFromHex(id)
	return err == nil
}

// NewObjectID generates a new ObjectID.
func (Utils) NewObjectID() primitive.ObjectID {
	return primitive.NewObjectID()
}

// NilObjectID returns a nil ObjectID.
func (Utils) NilObjectID() primitive.ObjectID {
	return primitive.NilObjectID
}

// IsNilObjectID checks if an ObjectID is nil.
func (Utils) IsNilObjectID(id primitive.ObjectID) bool {
	return id == primitive.NilObjectID
}

// ObjectIDFromTimestamp creates an ObjectID from a timestamp.
func (Utils) ObjectIDFromTimestamp(timestamp int64) primitive.ObjectID {
	return primitive.NewObjectIDFromTimestamp(
		primitive.NewDateTimeFromTime(primitive.DateTime(timestamp).Time()).Time(),
	)
}

// Filter creates a simple MongoDB filter.
func Filter() *FilterBuilder {
	return &FilterBuilder{
		filter: make(primitive.M),
	}
}

// FilterBuilder helps build MongoDB filters.
type FilterBuilder struct {
	filter primitive.M
}

// Eq adds an equality condition.
func (f *FilterBuilder) Eq(field string, value any) *FilterBuilder {
	f.filter[field] = value
	return f
}

// Ne adds a not-equal condition.
func (f *FilterBuilder) Ne(field string, value any) *FilterBuilder {
	f.filter[field] = primitive.M{"$ne": value}
	return f
}

// Gt adds a greater-than condition.
func (f *FilterBuilder) Gt(field string, value any) *FilterBuilder {
	f.filter[field] = primitive.M{"$gt": value}
	return f
}

// Gte adds a greater-than-or-equal condition.
func (f *FilterBuilder) Gte(field string, value any) *FilterBuilder {
	f.filter[field] = primitive.M{"$gte": value}
	return f
}

// Lt adds a less-than condition.
func (f *FilterBuilder) Lt(field string, value any) *FilterBuilder {
	f.filter[field] = primitive.M{"$lt": value}
	return f
}

// Lte adds a less-than-or-equal condition.
func (f *FilterBuilder) Lte(field string, value any) *FilterBuilder {
	f.filter[field] = primitive.M{"$lte": value}
	return f
}

// In adds an $in condition.
func (f *FilterBuilder) In(field string, values any) *FilterBuilder {
	f.filter[field] = primitive.M{"$in": values}
	return f
}

// Nin adds a $nin condition.
func (f *FilterBuilder) Nin(field string, values any) *FilterBuilder {
	f.filter[field] = primitive.M{"$nin": values}
	return f
}

// Exists adds an $exists condition.
func (f *FilterBuilder) Exists(field string, exists bool) *FilterBuilder {
	f.filter[field] = primitive.M{"$exists": exists}
	return f
}

// Regex adds a regex condition.
func (f *FilterBuilder) Regex(field, pattern string, options string) *FilterBuilder {
	f.filter[field] = primitive.M{"$regex": pattern, "$options": options}
	return f
}

// Build returns the built filter.
func (f *FilterBuilder) Build() primitive.M {
	return f.filter
}

// Update creates a simple MongoDB update document.
func Update() *UpdateBuilder {
	return &UpdateBuilder{
		set:   make(primitive.M),
		unset: make(primitive.M),
		inc:   make(primitive.M),
		push:  make(primitive.M),
		pull:  make(primitive.M),
	}
}

// UpdateBuilder helps build MongoDB update documents.
type UpdateBuilder struct {
	set   primitive.M
	unset primitive.M
	inc   primitive.M
	push  primitive.M
	pull  primitive.M
}

// Set adds a $set operation.
func (u *UpdateBuilder) Set(field string, value any) *UpdateBuilder {
	u.set[field] = value
	return u
}

// Unset adds an $unset operation.
func (u *UpdateBuilder) Unset(field string) *UpdateBuilder {
	u.unset[field] = ""
	return u
}

// Inc adds an $inc operation.
func (u *UpdateBuilder) Inc(field string, value any) *UpdateBuilder {
	u.inc[field] = value
	return u
}

// Push adds a $push operation.
func (u *UpdateBuilder) Push(field string, value any) *UpdateBuilder {
	u.push[field] = value
	return u
}

// Pull adds a $pull operation.
func (u *UpdateBuilder) Pull(field string, value any) *UpdateBuilder {
	u.pull[field] = value
	return u
}

// Build returns the built update document.
func (u *UpdateBuilder) Build() primitive.M {
	update := make(primitive.M)

	if len(u.set) > 0 {
		update["$set"] = u.set
	}
	if len(u.unset) > 0 {
		update["$unset"] = u.unset
	}
	if len(u.inc) > 0 {
		update["$inc"] = u.inc
	}
	if len(u.push) > 0 {
		update["$push"] = u.push
	}
	if len(u.pull) > 0 {
		update["$pull"] = u.pull
	}

	return update
}
