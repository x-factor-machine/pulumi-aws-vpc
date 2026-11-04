package vpc

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type buildCtx struct {
	ctx      *pulumi.Context
	labels   Labels
	baseTags pulumi.StringMap
	tagger   Tagger
	parent   pulumi.ResourceOption
}

func (b buildCtx) opts(extra ...pulumi.ResourceOption) []pulumi.ResourceOption {
	out := make([]pulumi.ResourceOption, 0, len(extra)+1)
	if b.parent != nil {
		out = append(out, b.parent)
	}
	out = append(out, extra...)
	return out
}

func (b buildCtx) tags(extra ...pulumi.StringMap) pulumi.StringMap {
	return mergeTags(b.tagger, b.baseTags, extra...)
}
