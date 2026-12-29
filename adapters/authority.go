package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-lib/go/input"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
	"github.com/topsinoty/topsi-pkgm/bindings/policy"
	"github.com/topsinoty/topsi-pkgm/bindings/process"
)

type Visitor struct{}

func (Visitor) Authorize(string) error {
	return nil
}

type Authority struct {
	rules types.Rules
}

func NewAuthority(source []byte) Authority {
	declared, _ := input.TOML[struct{ Allow []types.Rule }](source, values.Invalid)

	return Authority{rules: types.Rules(cm.ToList(declared.Allow))}
}

func (authority Authority) Authorize(operation string) error {
	origin, err := wire.Take(process.Origin())

	if err != nil {
		return err
	}

	return wire.Ended(policy.Check(types.ID(operation), origin.Roles, authority.rules, "os.packages#Packages"))
}
