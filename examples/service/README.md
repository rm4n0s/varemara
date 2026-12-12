# A service over a repository

Errors with a tag, metadata and a route, as a program has them that answers requests. The tests check the whole route of every error, and `varemara test` fails when a tag has no such test.

```
varemara run examples/service
varemara test examples/service
varemara cant examples/service UserService.CreateUser
```
