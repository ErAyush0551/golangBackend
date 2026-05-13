package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

//primitive.ObjectID is a type from the MongoDB driver that represents the unique identifier for documents in MongoDB. The bson:"_id,omitempty" tag indicates that this field corresponds to the "_id" field in the MongoDB document, and it will be omitted from the JSON output if it is empty. The json:"id,omitempty" tag specifies that when this struct is serialized to JSON, the field will be named "id" and will also be omitted if it is empty.


type Netflix struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Movie     string              `bson:"moviename" json:"movie,omitempty"`
	Watched   bool               `json:"watched,omitempty"`
}