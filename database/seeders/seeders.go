// Package seeders fills the database with sample data: `db:seed`, or
// `migrate:fresh --seed` to start from an empty table.
package seeders

import (
	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "todos", Run: todos},
}
