// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// User is the golang structure for table user.
type User struct {
	Id     uint   `json:"id"     orm:"id"     description:"user id"`    // user id
	Name   string `json:"name"   orm:"name"   description:"yonghuming"` // yonghuming
	Status int    `json:"status" orm:"status" description:"zhaungtai"`  // zhaungtai
	Age    uint   `json:"age"    orm:"age"    description:"nianling"`   // nianling
}
