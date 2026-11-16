package userrole

const userRoleColumns = `name, description, assignable`

const sqlUserRoleListAssignable = `
SELECT ` + userRoleColumns + `
FROM user_roles
WHERE assignable = true
ORDER BY name ASC`
