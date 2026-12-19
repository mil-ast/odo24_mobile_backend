package domain

type Car struct {
	CarID         uint64       `json:"car_id"`
	Name          string       `json:"name"`
	Odo           uint32       `json:"odo"`
	Avatar        bool         `json:"avatar"`
	ServicesTotal uint32       `json:"services_total"`
	CarExtData    []CarExtData `json:"car_ext_data"`
}

type CarCreate struct {
	Name   string
	Odo    uint32
	Avatar bool
}

type CarExtData struct {
	ServiceOdo uint32 `json:"odo"`
	NextOdo    uint32 `json:"next_odo"`
	GroupName  string `json:"group_name"`
}

type CarExtDataV2 struct {
	ServiceOdo uint32 `json:"service_odo"`
	LeftOdo    uint32 `json:"left_odo"`
	GroupName  string `json:"group_name"`
}

type CarV2 struct {
	CarID         uint64         `json:"car_id"`
	Name          string         `json:"name"`
	Odo           uint32         `json:"odo"`
	Avatar        bool           `json:"avatar"`
	ServicesTotal uint32         `json:"services_total"`
	CarExtData    []CarExtDataV2 `json:"car_ext_data"`
}

type Group struct {
	GroupID      uint64        `json:"group_id"`
	Name         string        `json:"name"`
	Sort         uint32        `json:"sort"`
	GroupExtData *GroupExtData `json:"group_ext_data,omitempty"`
}

type GroupExtData struct {
	LeftOdo    uint32 `json:"left_odo"`
	ServiceOdo uint32 `json:"service_odo"`
}

type GroupServiceHint struct {
	GroupID      uint64
	ServiceOdo   uint32
	NextDistance uint32
	CarOdo       uint32
}

type CarService struct {
	ServiceID    uint64  `json:"service_id"`
	Odo          *uint32 `json:"odo"`
	NextDistance *uint32 `json:"next_distance"`
	Dt           string  `json:"dt"`
	Description  *string `json:"description"`
	Price        *uint32 `json:"price"`
}

type CarServiceRow struct {
	ServiceID   uint64
	GroupID     uint64
	Dt          string
	Odo         *uint32
	Price       *uint32
	Description *string
}

type CarServiceCreate struct {
	CarID        uint64
	GroupID      uint64
	Odo          *uint32
	NextDistance *uint32
	Dt           string
	Description  *string
	Price        *uint32
}

type CarServiceUpdate struct {
	ServiceID    uint64
	Odo          *uint32
	NextDistance *uint32
	Dt           string
	Description  *string
	Price        *uint32
}

type UserCredentials struct {
	UserID       uint64
	PasswordHash []byte
	Salt         []byte
}

type AuthResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AppVersion struct {
	VersionCode int    `json:"version_code"`
	VersionName string `json:"version_name"`
}
