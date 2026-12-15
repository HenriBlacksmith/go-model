package models

type UserEventType string

const (
	UserEventCreation UserEventType = "creation"
	UserEventUpdate   UserEventType = "update"
	UserEventDeletion UserEventType = "deletion"
)

type UserEvent struct {
	Type UserEventType
}
