package mcp

const instructions = `Beacon manages feature flags. An organization holds projects, a project holds environments such as staging and
production, and each environment holds its own flags: a flag key exists separately in every environment.

- Find your way with list_projects (each project's "key"), then list_environments (each environment's numeric "id"),
  then list_flags (each flag's "id"). Tools take project_key, environment_id and flag_id.
- Lists return {items, next_cursor}. Pass next_cursor back as cursor for the next page; null means the last page.
- A flag has a type (BOOLEAN, STRING, NUMBER or JSON) and ordered rules of {expression, value}. The first rule whose
  expression matches decides the value; a rule without an expression matches everyone and may only be last. Values
  must be of the flag's type. Beacon stores no default: when no rule matches, or the flag is off, outside its
  starts_at and ends_at, or outside its rollout, the service uses the default it passes in.
- Expressions compare dotted paths into the data services send:
    Rider.age > 20 and Rider.city == "Bangalore"
    Rider.plan in one of ["pro", "team"] or Rider.tags in all of ["vip", "new"]
    not(Rider.active == true) and in segment "beta-riders"
  Numbers take > < >= <= ==; strings and booleans only ==. There is no !=, so use not(...). and, or, not, true and
  false are lowercase; strings are double-quoted.
- list_attributes lists the paths a project's services send, list_segments the segments rules can name, and
  list_rollout_strategies the rollouts a flag can copy. check_rules warns about rules that don't fit them.
- update_flag replaces the flag's name, description, rules, rollout, starts_at and ends_at, and needs its current
  version from get_flag. Send each rule's id back to keep it. On "flag was changed since you read it", read the flag
  again. patch_flag turns a flag on or off, or sets its tags or temporary mark, without a new version.
- Test with test_flag, which evaluates rules even while the flag is off, before turning a flag on.
- In a protected environment ("protected": true in list_environments), a flag write, or an edit to a segment its flags
  use, doesn't apply yet. The tool returns a change request with "status": "PENDING" instead of the flag or segment, and
  a person must approve it in Beacon; you can't. Tell the user it is waiting, and check it with get_change_request.
- Times are RFC 3339, such as 2026-11-08T09:00:00Z.
- A failed call starts with an HTTP status: 400 invalid input, 403 your key isn't allowed the action, 404 the project,
  environment or flag doesn't exist or isn't visible to you, 409 a conflict such as a stale version.
- A project API key works only in its own project and only for its scopes: list_projects refuses it, so ask the user
  for the project key.`
