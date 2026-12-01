// Package posts задаёт стороны, которыми управляют игроки.
package posts

// ID - пост в канале. Запад у того, кто открыл канал;
// восток у гостя или у бота в одиночной игре.
type ID string

// Посты канала.
const (
	West ID = "west"
	East ID = "east"
)

// IsValid - p один из постов канала.
func (p ID) IsValid() bool {
	switch p {
	case West, East:
		return true
	}
	return false
}
