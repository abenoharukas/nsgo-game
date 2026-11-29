# Gameplay tags

`pkg/tags` provides a versioned YAML registry, interned hierarchical tags, reference-counted containers and all/any/none queries. Parent tags match descendants.

```yaml
version: 1
tags:
  - name: status
    description: broad state
  - name: status.debuff.stun
  - name: weapon.fire
```

`Parse` and `Encode` refuse unknown fields, duplicate or malformed names, unsupported versions and trailing YAML documents, and `Parse` reports each as a `loaderr` error with its line and field. `Registry.Resolve` turns declared names into interned `Tag` values. `Container.Add` and `Remove` count independent grants, `Has` includes descendants, and `HasExact` checks only the granted tag. `ParseQueryNames` reads nestable `all`, `any`, `none`, `allOf`, `anyOf` and `noneOf` predicates. Resolve names once at load time, then call `Query.Match` in gameplay loops without allocations.

Existing inventory, cards and AI string fields remain compatible. The registry package does not yet make `game check` scan every existing YAML format or rename tags across files.
