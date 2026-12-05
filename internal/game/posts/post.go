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

// Post - пост участника в игровом контракте.
type Post = ID

// Посты канала.
const (
	PostWest = West
	PostEast = East
)

// OtherPost - противоположный пост.
func OtherPost(p Post) Post {
	if p == PostWest {
		return PostEast
	}
	return PostWest
}
