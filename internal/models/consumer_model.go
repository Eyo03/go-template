package models

type ConsumerModel struct {
    Key  string `json:"key"`
    ExpirationInMins int  `json:"expirationInMins"`
    Value map[string]interface{} `json:"value"`
}


