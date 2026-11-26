package models

import (
	"reflect"
	"testing"
)

func TestRoleAccountTypesAreDistinctAndShareUsersTable(t *testing.T) {
	roleTypes := []reflect.Type{
		reflect.TypeOf(Admin{}),
		reflect.TypeOf(Manager{}),
		reflect.TypeOf(Employee{}),
	}
	seen := make(map[reflect.Type]bool, len(roleTypes))
	for _, roleType := range roleTypes {
		if roleType == reflect.TypeOf(User{}) || seen[roleType] {
			t.Fatalf("role account type %v is not distinct", roleType)
		}
		seen[roleType] = true
	}

	if (Admin{}).TableName() != "users" || (Manager{}).TableName() != "users" || (Employee{}).TableName() != "users" {
		t.Fatal("role account types must map to the users table")
	}
}
