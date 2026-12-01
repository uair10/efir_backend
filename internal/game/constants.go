package game

import "github.com/uair10/efir_backend/internal/game/posts"

// Post - пост участника в игровом контракте.
type Post = posts.ID

// Посты канала.
const (
	PostWest = posts.West
	PostEast = posts.East
)

// Host - пост хоста.
const Host = PostWest

// Mode - режим игры.
type Mode string

// Режимы игры.
const (
	ModeSolo Mode = "solo"
	ModeCoop Mode = "coop"
)

// IsValid - m один из режимов игры.
func (m Mode) IsValid() bool {
	switch m {
	case ModeSolo, ModeCoop:
		return true
	}
	return false
}

// Phase обозначает этап смены от сбора игроков до завершения игры.
type Phase string

// Фазы игровой смены.
const (
	PhaseLobby    Phase = "lobby"
	PhaseStarting Phase = "starting"
	PhaseBriefing Phase = "briefing"
	PhaseDay      Phase = "day"
	PhaseNight    Phase = "night"
	PhaseReport   Phase = "report"
	PhaseEnd      Phase = "end"
)

// LogLevel - уровень записи в журнале.
type LogLevel string

// Категории сообщений журнала.
const (
	LogLevelInfo  LogLevel = "info"
	LogLevelMinor LogLevel = "minor"
	LogLevelRadio LogLevel = "radio"
	LogLevelAlert LogLevel = "alert"
	LogLevelHead  LogLevel = "head"
	LogLevelSum   LogLevel = "sum"
)

// OtherPost - противоположный пост.
func OtherPost(p Post) Post {
	if p == PostWest {
		return PostEast
	}
	return PostWest
}
