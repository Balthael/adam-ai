package intake

import (
	"strings"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/core"
)

// releasedTexts lists the SHA-256 of every text shipped for each static
// resource, oldest first, as embedded and before userEdit. When a text changes,
// append its new hash and keep the old ones: without them, updating or
// withdrawing an earlier installation stops on a file that Adam itself wrote.
var releasedTexts = map[string][]string{
	documentPackageID: {"a8a2246f1e3e83264c422686da82086c7dab71803ac41a259ff8a0e6b3abb626"},
	documentOperatorID: {
		"12c7be507ddb301f5e1e7d2a7cd8a63cd06a830ef5a61df3ddc0299c0c367c08",
		"d3f0ea00d149d782303318d803923bb2020e13c0eb32e878c6e57c539744f60f",
		"b88af7300d9ef05feaf9ef405f6c2483f8c57220289ebf10277b0cffed5e9c97",
		"3f3cc51b39b041ac4ec780225603579212727ae86dac73ec0f15e5d4dd3f1ea3",
	},
	documentTUIID: {
		"597fbb160b0c73b21157738ba3b0b4800c44b10f3483b58495ece895515c1f1f",
		"273072095cf654d2756ce9b98f8513b9d634d40a6e8a2c6fe208ff93c146b394",
		"797fe09c8ef401c15a789753fc7b2448e0f0dcc4d0a2e931b9a1058eb1b2b7b3",
		"ed184522b76e9f94a4d34667a53acc3acd6724861f471bbfc9fb187a4c13f73b",
	},
	documentServerID: {"e819c00d889c0b1703ea5cb2abfd3a43831fde53100a44f3a030b7f9a9fb924a"},
	httpReviewID: {
		"76385486142f73840abc19f7ea11c0ee05ff9d9c792f047e0fcdfa8102d4e876",
		"4d68c1a5773f86b8b535f10a0bc29aac6fcd149fe21bad70e10293064b2a7896",
	},
	httpTransportID: {
		"a67c2fa9be9ca93bf95ab8edbe9115af1d6c2a860870cd69ec02db712eb8cd53",
		"23f26f4424949d7cc71c763fab0daf7489de7a98025b9072d849f151383de02d",
	},
	cookieReviewID: {
		"c6b1a278fda878e65f8c2365b3c6e28b678ce0079882422d0142f03f8fa15556",
		"af9ea1007510ca3c18955ab819bca6660db5d9af1a6fffde4b45bc9512e11125",
	},
	core.EngagementIntakeID: {"04e3ea5db2aab501f5314b3c4e2b5eeb05557ec2601196c9db3d267e13800823"},
	core.ScopeHandlingID:    {"01d96dcb9c33b1a2dadf8c00d3bcce46b6e9dda89a188bdadea5f0da18294285"},
	core.EvidenceHandlingID: {"26389999b95c063b0ccacb5f6d5dc98a6b87ef0db8b97759a01985649843a988"},
	core.HypothesisID:       {"f757405669efec12c3d5cc035c465b16d8aeb6f0d8193fea7e470e1dc02bf2ed"},
	core.FindingReviewID:    {"bdaedb60647d012d02a22f470227c08638932873e9763afb640e7c54dfc21990"},
	"adam-web-assessment": {
		"a92ed86cc2db617dea41bc934977f1833fa3279b8fceac0c2e007bab9b7d8092",
		"4a41001c6b11d4701f859f30ec2a2447267d496a9e7e3215dee1bcfa62aaf355",
		"a1fa16ca90b2e6743dead2ff128fd33645ec59a2ddbbb364d8a3a7e37c2caf32",
	},
	"adam-web-recon": {
		"b0503448c8342ce63480f3d60c325144820802eb8db1b78db833c195d7a9652d",
		"893970294a75ba2626978b05700f408519a33131df6ef526197c9fff3abe0a2e",
		"00c5554ef93d6f17b9da57910f2e657aefc08d5c7c6449b23b6afe9a32ae6822",
	},
	"adam-web-authentication": {"02e37e1b720c95d201af45db925a19c374d27b669ede3678fc6b664e229f3c37"},
	"adam-web-token-review":   {"e239ba0be7df5c0fd3dd0eca00c555407b8cc0a15f07d8adb4e38d54a93fa42c"},
	"adam-web-access-control": {"d8c3d96af225151b9e466734406cb5dcc38a01a83c99fdd48a913edc393ffe1b"},
	"adam-web-injection":      {"8b262bfb35b949837b8570c990dfa8cfbd757b65b5a3fd411a34277557411ad9"},
	"adam-web-server-side":    {"90c80e0e68353fb32fb95d904912cba6df3da4b845feaa435fc5055c622a1ffc"},
	"adam-web-client-side":    {"41c25fb9b7d9173e71e59089f3afeb4d402e8ea5d165600b1bf3da1460ae7c91"},
	"adam-web-business-logic": {"d4b7d3fd48276a390d450ad53c41526466fe5a3fb1f3dc793cfe92c38e07648b"},
	"adam-web-configuration": {
		"a4e29732ee326245041caa735af739b0beedc8f118a35f4ba3220200a50f62a0",
		"033e41c6496aa04faa7e6a7a81d1603f8b7bff66e7bd54397eace20986007224",
	},
	scanToolsID: {"371c175bb9f885a76ab7c1ff911ed24a1376e7ff144cdbe4860774cb13326b8d"},
}

// userEdit is the only change a user installation makes to a released text:
// skills stay out of other agents' catalogs, and the shortcut names the agent
// that holds its instructions. Both values are empty when nothing changes.
func (s Site) userEdit() (released, installed string) {
	switch {
	case s.userRoot == "":
		return "", ""
	case s.resource.id == httpReviewID:
		return "your project instructions", "your Adam-Orchestrator instructions"
	case strings.HasPrefix(s.resource.path, ".opencode/skills/"):
		return "\nmetadata:\n", "\nmetadata:\n  opencode/autoinvoke: false\n"
	}
	return "", ""
}

// releasedText undoes userEdit, so that one hash per released text recognizes
// both installations. It refuses a text this installation would not have written.
func (s Site) releasedText(file string) (string, bool) {
	released, installed := s.userEdit()
	text := strings.Replace(file, installed, released, 1)
	return text, strings.Replace(text, released, installed, 1) == file
}
