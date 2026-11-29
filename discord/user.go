package discord

// User is a Discord user object.
type User struct {
	ID            ID      `json:"id"`
	Username      string  `json:"username"`
	Discriminator string  `json:"discriminator,omitempty"`
	GlobalName    string  `json:"global_name,omitempty"`
	Avatar        *string `json:"avatar"`
	Bot           bool    `json:"bot,omitempty"`
	System        bool    `json:"system,omitempty"`
	MFAEnabled    bool    `json:"mfa_enabled,omitempty"`
	Banner        *string `json:"banner,omitempty"`
	AccentColor   *int    `json:"accent_color,omitempty"`
	Locale        string  `json:"locale,omitempty"`
	Verified      bool    `json:"verified,omitempty"`
	Email         string  `json:"email,omitempty"`
	Flags         int     `json:"flags,omitempty"`
	PremiumType   int     `json:"premium_type,omitempty"`
	PublicFlags   int     `json:"public_flags,omitempty"`
}

func (u *User) Tag() string {
	if u.Discriminator != "" && u.Discriminator != "0" {
		return u.Username + "#" + u.Discriminator
	}
	return u.Username
}

func (u *User) AvatarURL(size ...int) string {
	s := 1024
	if len(size) > 0 && size[0] > 0 {
		s = size[0]
	}
	if s < 16 {
		s = 16
	}
	if s > 4096 {
		s = 4096
	}
	if u.Avatar == nil || *u.Avatar == "" {
		return defaultAvatarURL(u, s)
	}
	ext := "png"
	if len(*u.Avatar) > 2 && (*u.Avatar)[:2] == "a_" {
		ext = "gif"
	}
	return "https://cdn.discordapp.com/avatars/" + string(u.ID) + "/" + *u.Avatar + "." + ext + "?size=" + itoa(s)
}

func defaultAvatarURL(u *User, size int) string {
	idx := 0
	if len(u.Discriminator) > 0 && u.Discriminator != "0" {
		n := 0
		for _, c := range u.Discriminator {
			n = n*10 + int(c-48)
		}
		idx = n % 5
	} else if u.ID != "" {
		if v, err := u.ID.Uint64(); err == nil {
			idx = int((v >> 22) % 6)
		}
	}
	return "https://cdn.discordapp.com/embed/avatars/" + itoa(idx) + ".png?size=" + itoa(size)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte(48 + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// Connection is a linked third-party account.
type Connection struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Revoked      bool   `json:"revoked,omitempty"`
	Verified     bool   `json:"verified"`
	FriendSync   bool   `json:"friend_sync"`
	ShowActivity bool   `json:"show_activity"`
	Visibility   int    `json:"visibility"`
}
