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

// TODO: Change the IDs to the pokerogueserver ids
var discordAdminRoles = []discordAdminRole{
	{id: "1247264479142608987", role: AdminRoleDev},
	{id: "1280203087491104819", role: AdminRoleBugReportManager},
	{id: "1281538441875689552", role: AdminRoleHelper},
	{id: "1237081340420161718", role: AdminRoleBalance},
	{id: "1242276202090074284", role: AdminRoleDivHead},
}

type AdminPermission int

const (
	AdminAccountView AdminPermission = iota
	AdminAccountManage
	AdminDailySeed
	AdminInbox
)

var rolePermissions = map[AdminRole][]AdminPermission{
	AdminRoleDev:              {AdminAccountView, AdminAccountManage, AdminDailySeed, AdminInbox},
	AdminRoleBugReportManager: {AdminAccountView},
	AdminRoleHelper:           {AdminAccountView, AdminAccountManage},
	AdminRoleBalance:          {AdminDailySeed},
	AdminRoleDivHead:          {AdminInbox, AdminAccountView, AdminAccountManage},
}
