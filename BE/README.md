# Go Boilerplate

A small Gin and GORM API with a test entity, a related test option, and form-based CRUD endpoints. It reads its settings from `config.toml`, automatically creates the `test` and `testoption` tables, and seeds a `Default` test option on startup.

## Run

Create the MySQL database named in `config.toml` (default: `testing`) and start the API with `go run .`. Send form fields to routes under `/bookrepository/be/test`:

- `POST /create` — create (`name`, `description`, optional `test_option_id`)
- `POST /list` — paginated list (`filtersearch`, `page`, `pageSize`, `sort`, `sortColumn`)
- `POST /detail` — get one (`id`)
- `POST /edit` — update (`id`, `name`, `description`, optional `test_option_id`)
- `POST /delete` — soft delete (`id`)
- `POST /option/create` — create an option (`name`)
- `POST /option/list` — paginated option list (`filtersearch`, `page`, `pageSize`, `sort`, `sortColumn`)
- `POST /option/detail` — get one option (`id`)
- `POST /option/edit` — update an option (`id`, `name`)
- `POST /option/delete` — soft delete an option (`id`)

Both entities use UUID string IDs, millisecond timestamps, and an auto-incrementing sequence. `test.test_option_id` links each test to a test option; the service checks that the selected option exists. Test responses use DTOs to include the option details without embedding a GORM association in the entity. The project keeps the `entity`, `src/controllers`, `src/dto`, `src/service`, and `src/router` package layout.
