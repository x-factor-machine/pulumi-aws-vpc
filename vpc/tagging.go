package vpc

import "github.com/pulumi/pulumi/sdk/v3/go/pulumi"

type Tagger func(tags pulumi.StringMap) pulumi.StringMap

func passthroughTagger(tags pulumi.StringMap) pulumi.StringMap {
	return tags
}

func mergeTags(tagger Tagger, base pulumi.StringMap, extra ...pulumi.StringMap) pulumi.StringMap {
	if tagger == nil {
		tagger = passthroughTagger
	}
	out := pulumi.StringMap{}
	for k, v := range tagger(base) {
		out[k] = v
	}
	for _, m := range extra {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}
