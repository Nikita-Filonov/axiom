# 📘 Usage

This directory contains a working example of a small test framework built on Go's `testing` package.
Follow the login case from shared platform settings to a domain runner, a fixture and two test steps.

---

## 📑 Table of Contents

- [Overview](#overview)
- [Example](#example)
- [Configuration](#configuration)
- [Lifecycle](#lifecycle)
- [Other cases](#other-cases)

---

## Overview

- **Platform** — [runner.go](./runner.go) defines `BaseRunner` with shared metadata, context and execution settings.
- **Domain** — [users_runner.go](./users_runner.go) extends it with users API settings.
- **Admin** — [users_admin_runner.go](./users_admin_runner.go) adds admin metadata to the users runner.
- **Cases** — [users_test.go](./users_test.go) and [users_admin_test.go](./users_admin_test.go) use their domain runners.
- **Fixtures** — [fixtures.go](./fixtures.go) builds a user from the environment in the shared configuration.

---

## Example

Run the whole package or just the login scenario from the repository root.

```sh
go test -v ./docs/usage
go test -v -run '^TestUserLogin$' ./docs/usage
```

In [TestUserLogin](./users_test.go), the case registers the user fixture. The first step asks for the user,
which also loads the configuration registered by `BaseRunner`.

```go
func TestUserLogin(t *testing.T) {
	c := axiom.NewCase(
		axiom.WithCaseName("user can login"),
		axiom.WithCaseMeta(
			axiom.WithMetaStory("login"),
			axiom.WithMetaTag("smoke"),
		),
		axiom.WithCaseFixture("user", usage.UserFixture),
	)

	usage.UsersRunner.RunCase(t, c, func(cfg *axiom.Config) {
		cfg.Step("prepare user", func() {
			// UserFixture resolves ConfigFixture on first use.
			user := axiom.GetFixture[string](cfg, "user")
			fmt.Println("using:", user)
		})

		cfg.Step("login", func() {
			fmt.Println("login OK")
		})
	})
}
```

**Expected result**

The login test prints these lines between Go's test markers.

```text
using: user@staging
login OK
cleanup user: user@staging
cleanup config
```

---

## Configuration

```text
BaseRunner
└── UsersRunner
    └── UsersAdminRunner
```

| Runner             | Adds or overrides                                                                                                        |
|--------------------|--------------------------------------------------------------------------------------------------------------------------|
| `BaseRunner`       | Epic `platform`, layer `e2e`, normal severity, `env=staging`, two attempts, parallel execution and the `config` fixture. |
| `UsersRunner`      | Feature `users`, tags `users` and `auth`, and `service=users-api`.                                                       |
| `UsersAdminRunner` | Feature `admin` replaces `users`. Tag `admin` joins the inherited tags.                                                  |

Each [join](../runner#joining-and-copying-runners) creates a separate runner. A test only needs to
know which domain runner to use and which settings to override.

---

## Lifecycle

1. The login case asks for `user`. `UserFixture` asks for `config`.
2. `ConfigFixture` reads `env` and builds the staging URL. `UserFixture` returns `user@staging`.
3. After the body, [fixture cleanup](../fixture#lifecycle-guarantees) runs in reverse setup order.
   The user is released before the configuration.

The example uses per-attempt fixtures. For shared resources or runner hooks across independent
top-level tests, give the runner a [package boundary](../package) in `TestMain`.

---

## Other cases

| Test                            | What to look for                                                                                                                                           |
|---------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `TestUserLogin_InvalidPassword` | A negative scenario reuses the user fixture with a different tag.                                                                                          |
| `TestUserLogin_FlakyBackend`    | The case raises the attempt limit to five. Printing a timeout alone leaves the first attempt passing. See [Retry](../retry#example) for an actual failure. |
| `TestUserLogin_WithParams`      | The case supplies typed [login parameters](../params).                                                                                                     |
| `TestAdminUserBan`              | The admin runner inherits platform defaults. The case never requests a fixture, so no fixture setup runs.                                                  |
