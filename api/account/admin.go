/*
	Copyright (C) 2024 - 2026  Pagefault Games

	This program is free software: you can redistribute it and/or modify
	it under the terms of the GNU Affero General Public License as published by
	the Free Software Foundation, either version 3 of the License, or
	(at your option) any later version.

	This program is distributed in the hope that it will be useful,
	but WITHOUT ANY WARRANTY; without even the implied warranty of
	MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
	GNU Affero General Public License for more details.

	You should have received a copy of the GNU Affero General Public License
	along with this program.  If not, see <http://www.gnu.org/licenses/>.
*/

package account

import "os"

type AdminRole int

// Has to match the client side `AdminRole` enum

const (
	AdminRoleDev AdminRole = iota
	AdminRoleBugReportManager
	AdminRoleHelper
	AdminRoleBalance
	AdminRoleDivHead
)

type discordAdminRole struct {
	id   string
	role AdminRole
}

var discordAdminRoles = []discordAdminRole{
	{id: os.Getenv("adminRoleDev"), role: AdminRoleDev},
	{id: os.Getenv("adminRoleBugReportManager"), role: AdminRoleBugReportManager},
	{id: os.Getenv("adminRoleHelper"), role: AdminRoleHelper},
	{id: os.Getenv("adminRoleBalance"), role: AdminRoleBalance},
	{id: os.Getenv("adminRoleDivHead"), role: AdminRoleDivHead},
}

type AdminPermission int

const (
	AdminAccountView AdminPermission = 1 << iota
	AdminAccountManage
	AdminDailySeed
	AdminInbox
)

var rolePermissions = map[AdminRole]AdminPermission{
	AdminRoleDev:              AdminAccountView | AdminAccountManage | AdminDailySeed | AdminInbox,
	AdminRoleBugReportManager: AdminAccountView,
	AdminRoleHelper:           AdminAccountView | AdminAccountManage,
	AdminRoleBalance:          AdminDailySeed,
	AdminRoleDivHead:          AdminInbox | AdminAccountView | AdminAccountManage,
}
