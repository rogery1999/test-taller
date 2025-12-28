package dtos

import (
	"errors"
	"fmt"
	"time"
)

const (
	maxTitleLength = 100
)

type CreateEventDTO struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	StartTime   *time.Time `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
}

func (dto *CreateEventDTO) Validate() error {
	if dto.Title == "" {
		return errors.New("title is required")
	}

	if len(dto.Title) > maxTitleLength {
		return fmt.Errorf("title must be less than or equal to %d characters", maxTitleLength)
	}

	if dto.StartTime == nil {
		return errors.New("start time is required")
	}

	if dto.EndTime == nil {
		return errors.New("end time is required")
	}

	if dto.StartTime.After(*dto.EndTime) {
		return errors.New("start time must be before end time")
	}

	return nil
}
