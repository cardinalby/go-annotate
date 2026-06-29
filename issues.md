# Outstanding issues

Architectural review findings not yet addressed. (Stale doc comments in `registry.go`/`getters.go`
have already been fixed; Bug 1 is documented by a guard test — see below.)

## Bugs / correctness risks

### 1. Func-pointer comparison in `concreteMethodFromExpr` (latent)
`internal/reflectx/method.go:53` identifies a method by `m.Func.Pointer() == pc` and returns the
**first** method in the receiver's method set whose pointer matches. `reflect` docs warn that a
func's `Pointer` is not a reliable identity, and a toolchain that performs identical-code folding
could fold two byte-identical methods to one code pointer, silently annotating the wrong method.

- **Status:** not reproducible on the gc toolchain — gc emits a distinct code symbol per method
  even for empty/identical bodies (verified with up to 10 identical and empty methods; PCs stay
  distinct and contiguous). The risk only materializes on a folding toolchain.
- **Guard:** `internal/reflectx/method_pccollision_test.go` skips today and flips to a failing
  reproduction if ever run where methods share a PC.
- **Hardening option:** cross-check the resolved method name (as `interfaceMethodFromExpr` already
  does) so a collision degrades to an error instead of a wrong result.

## API design issues

### 2. Global singleton registry
`globalRegistry` is package-level and the `registry` type is private, so consumers get zero
isolation — no way to reset state between their own tests, and no independent annotation sets. The
public tests work around this by declaring a unique type per test; real registry behavior is only
exercised through the private `registry` type.

- **Suggested fix:** the `slog`/`http.DefaultServeMux` pattern — expose a public `Registry` type
  with methods, keep package-level `Type`/`Field`/`Method`/`Get` as thin wrappers over a `Default`
  registry. Backward-compatible for existing callers.

### 3. "One `Add` per target, ever" defeats cross-cutting use
`registry.go:98` panics if a target is annotated by more than one `Add` call in the whole program.
The motivating use case (ORM + validation + HTTP annotations on a shared domain type, contributed
from different packages' `init`) naturally wants multiple packages annotating the same `User` —
today the second package panics.

- **Suggested fix:** allow accumulation across `Add` calls while keeping the non-repeatable-type
  guard. Changes semantics — needs a decision.

### 4. Inconsistent error strategy
Mutators panic (`Method(expr)`, `FieldsOf().Name()`) while reflect-readers return errors
(`ReflectMethod`, `Field(ref)` is total). The split (mutate → panic, reflect-read → error) is
defensible but undocumented; state it as a principle so it doesn't read as ad hoc.

### 5. No enumeration / introspection
You can only look up targets you already know. Frameworks (ORM, validation) typically need "give me
all annotated types/fields." There is no `Range`/`AllTypes`. Caps the library's reach; may be
intentional.

## Minor

### 6. `getAnnotationConfig` only memoizes for `Configurable` types
Non-configurable annotations re-do the type assertion on every `Add`. Negligible (init-time only).

### 7. Ignore-only target still marks the key as "added"
`add` stores the target key even when every annotation was `Ignore`d, so a later `Add` to that
target panics "already added" with an empty collection. Probably fine, but surprising — worth a
one-line doc note.
