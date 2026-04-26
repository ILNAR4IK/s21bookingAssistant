package models

import (
	"encoding/json"
	"time"
)

type Payload struct {
	Message string `json:"message"`
}

type CreateDirectMessageRequest struct {
	Msg    string   `json:"msg"`
	ID     string   `json:"id"`
	Method string   `json:"method"`
	Params []string `json:"params"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type CreateDirectMessageResponse struct {
	Msg    string `json:"msg"`
	ID     string `json:"id"`
	Result struct {
		T         string   `json:"t"`
		Rid       string   `json:"rid"`
		Usernames []string `json:"usernames"`
	} `json:"result"`
}

type SendMessageRequest struct {
	Msg    string              `json:"msg,omitempty"`
	Id     int                 `json:"id,omitempty"`
	Method string              `json:"method,omitempty"`
	Params []SendMessageParams `json:"params,omitempty"`
}

type SendMessageParams struct {
	Id  string `json:"_id,omitempty"`
	Rid string `json:"rid,omitempty"`
	Msg string `json:"msg,omitempty"`
}

type SendMessageResponse struct {
	Msg    string `json:"msg"`
	ID     string `json:"id"`
	Result struct {
		ID  string `json:"_id"`
		Rid string `json:"rid"`
		Msg string `json:"msg"`
		Ts  struct {
			Date int64 `json:"$date"`
		} `json:"ts"`
		U struct {
			ID       string `json:"_id"`
			Username string `json:"username"`
			Name     string `json:"name"`
		} `json:"u"`
		UpdatedAt struct {
			Date int64 `json:"$date"`
		} `json:"_updatedAt"`
		Urls     []json.RawMessage `json:"urls"`
		Mentions []json.RawMessage `json:"mentions"`
		Channels []json.RawMessage `json:"channels"`
		Md       []struct {
			Type  string `json:"type"`
			Value []struct {
				Type  string `json:"type"`
				Value string `json:"value"`
			} `json:"value"`
		} `json:"md"`
	} `json:"result"`
}

type AuthResponse struct {
	Status string `json:"status"`
	Data   struct {
		UserID    string `json:"userId"`
		AuthToken string `json:"authToken"`
		Me        struct {
			ID       string `json:"_id"`
			Services struct {
				Email2Fa struct {
					Enabled bool `json:"enabled"`
				} `json:"email2fa"`
				Password struct {
					Exists bool `json:"exists"`
				} `json:"password"`
			} `json:"services"`
			Username string `json:"username"`
			Emails   []struct {
				Address  string `json:"address"`
				Verified bool   `json:"verified"`
			} `json:"emails"`
			Roles     []string  `json:"roles"`
			Status    string    `json:"status"`
			Active    bool      `json:"active"`
			Name      string    `json:"name"`
			UpdatedAt time.Time `json:"_updatedAt"`
			Settings  struct {
				Profile struct {
				} `json:"profile"`
				Preferences struct {
					EnableAutoAway                        bool     `json:"enableAutoAway"`
					IdleTimeLimit                         int      `json:"idleTimeLimit"`
					DesktopNotificationRequireInteraction bool     `json:"desktopNotificationRequireInteraction"`
					DesktopNotifications                  string   `json:"desktopNotifications"`
					PushNotifications                     string   `json:"pushNotifications"`
					UnreadAlert                           bool     `json:"unreadAlert"`
					UseEmojis                             bool     `json:"useEmojis"`
					ConvertASCIIEmoji                     bool     `json:"convertAsciiEmoji"`
					AutoImageLoad                         bool     `json:"autoImageLoad"`
					SaveMobileBandwidth                   bool     `json:"saveMobileBandwidth"`
					CollapseMediaByDefault                bool     `json:"collapseMediaByDefault"`
					HideUsernames                         bool     `json:"hideUsernames"`
					HideRoles                             bool     `json:"hideRoles"`
					HideFlexTab                           bool     `json:"hideFlexTab"`
					DisplayAvatars                        bool     `json:"displayAvatars"`
					SidebarGroupByType                    bool     `json:"sidebarGroupByType"`
					SidebarViewMode                       string   `json:"sidebarViewMode"`
					SidebarDisplayAvatar                  bool     `json:"sidebarDisplayAvatar"`
					SidebarShowUnread                     bool     `json:"sidebarShowUnread"`
					SidebarSortby                         string   `json:"sidebarSortby"`
					AlsoSendThreadToChannel               string   `json:"alsoSendThreadToChannel"`
					SidebarShowFavorites                  bool     `json:"sidebarShowFavorites"`
					SendOnEnter                           string   `json:"sendOnEnter"`
					EmailNotificationMode                 string   `json:"emailNotificationMode"`
					NewRoomNotification                   string   `json:"newRoomNotification"`
					NewMessageNotification                string   `json:"newMessageNotification"`
					MuteFocusedConversations              bool     `json:"muteFocusedConversations"`
					NotificationsSoundVolume              int      `json:"notificationsSoundVolume"`
					ThemeAppearence                       string   `json:"themeAppearence"`
					ShowThreadsInMainChannel              bool     `json:"showThreadsInMainChannel"`
					OmnichannelTranscriptEmail            bool     `json:"omnichannelTranscriptEmail"`
					NotifyCalendarEvents                  bool     `json:"notifyCalendarEvents"`
					EnableMobileRinging                   bool     `json:"enableMobileRinging"`
					OmnichannelTranscriptPDF              bool     `json:"omnichannelTranscriptPDF"`
					SidebarSectionsOrder                  []string `json:"sidebarSectionsOrder"`
					FeaturesPreview                       string   `json:"featuresPreview"`
					MasterVolume                          int      `json:"masterVolume"`
					VoipRingerVolume                      int      `json:"voipRingerVolume"`
					DesktopNotificationVoiceCalls         bool     `json:"desktopNotificationVoiceCalls"`
				} `json:"preferences"`
				Calendar struct {
				} `json:"calendar"`
			} `json:"settings"`
			StatusConnection string `json:"statusConnection"`
			UtcOffset        int    `json:"utcOffset"`
			StatusText       string `json:"statusText"`
			StatusDefault    string `json:"statusDefault"`
			AvatarETag       string `json:"avatarETag"`
			AvatarOrigin     string `json:"avatarOrigin"`
			Email            string `json:"email"`
			AvatarURL        string `json:"avatarUrl"`
			IsOAuthUser      bool   `json:"isOAuthUser"`
		} `json:"me"`
	} `json:"data"`
	Success bool `json:"success"`
}
