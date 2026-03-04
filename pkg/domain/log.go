package audit

import "time"

type LogItem struct {
	Entity    string    `bson:"entity"`
	Action    string    `bson:"action"`
	EntityId  int64     `bson:"entity_id"`
	TimeStamp time.Time `bson:"timestamp"`
}
