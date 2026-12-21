/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package model

const TableNameAppUser = "app_user"

const (
	AppRoleAdmin  int32 = 1 // 管理员（创建者）
	AppRoleMember int32 = 2 // 普通成员
)

// AppUser stores per-app collaboration members and roles.
type AppUser struct {
	ID             int64 `gorm:"column:id;primaryKey;autoIncrement:true;comment:Primary Key ID" json:"id"`
	AppID          int64 `gorm:"column:app_id;not null;uniqueIndex:uniq_app_user,priority:1;index:idx_app_id;comment:App ID" json:"app_id"`
	UserID         int64 `gorm:"column:user_id;not null;uniqueIndex:uniq_app_user,priority:2;index:idx_user_id;comment:User ID" json:"user_id"`
	RoleType       int32 `gorm:"column:role_type;not null;default:2;comment:Role Type: 1.admin 2.member" json:"role_type"`
	RecentlyOpenAt int64 `gorm:"column:recently_open_at;not null;default:0;comment:Recently Open Time (Milliseconds)" json:"recently_open_at"`
	CreatedAt      int64 `gorm:"column:created_at;not null;autoCreateTime:milli;comment:Creation Time (Milliseconds)" json:"created_at"`
	UpdatedAt      int64 `gorm:"column:updated_at;not null;autoUpdateTime:milli;comment:Update Time (Milliseconds)" json:"updated_at"`
}

// TableName AppUser's table name.
func (*AppUser) TableName() string {
	return TableNameAppUser
}
