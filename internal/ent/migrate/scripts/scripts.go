package scripts

import _ "embed"

//go:embed immutable_concat_ws.sql
var ImmutableConcatWs string

//go:embed messages_triggers.sql
var MessagesTriggers string

//go:embed indexes.sql
var Indexes string

//go:embed extensions.sql
var Extensions string
