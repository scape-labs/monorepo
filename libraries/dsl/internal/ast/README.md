# dsl/internal/ast

Typed AST for `service.yaml`. The parser produces this AST; the compiler
consumes it. Keeping an AST (rather than working directly off `schema.Service`)
lets us add derived fields without polluting the schema package.

## Owner

Platform team.
