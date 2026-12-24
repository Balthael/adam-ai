package main

import (
	"os"
	"strings"
)

// Interactsh has no MCP server from its vendor. The operator selected the
// community server rek7/interactsh-mcp 0.1.1. The published wheel matched the
// reviewed source; session results carry no private key or secret.
// The CPython build and every wheel are pinned by SHA-256. The list is the
// Python 3.12 resolution of interactsh-mcp==0.1.1 with mcp<2.
const interactshSite = "lib/python3.12/site-packages"

var interactshPackages = []mcpArchive{
	{"https://github.com/astral-sh/python-build-standalone/releases/download/20261215/cpython-3.12.16%2B20261215-x86_64-unknown-linux-gnu-install_only_stripped.tar.gz", "482ab7e324d42b0701f9ae88a8a86e9591b84a9a89d69e91d760796474609aad", "python/", "", "", true},
	{"https://files.pythonhosted.org/packages/99/91/8acff4f5e50511b911bbccb72b8628a49c68ce14148cd9f6431094859a90/annotated_types-0.8.0-py3-none-any.whl", "f072f4d804ea359e4eaf198b1af7a8b0943881a87f31bb764f8bf219bb9419e0", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/a9/16/7757fb84c819accc7d7e9af5291b261e4abb8627ee040f99e7d35ef2457a/anyio-4.16.0-py3-none-any.whl", "c66ae634e0b8228396b801741beb3294326d4b6102f7bba4041c0dfb58c29026", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/64/b4/17d4b0b2a2dc85a6df63d1157e028ed19f90d4cd97c36717afef2bc2f395/attrs-26.1.0-py3-none-any.whl", "c647aa4a12dfbad9333ca4e71fe62ddc36f4e63b2d260a37a8b83d2f043ac309", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/6d/39/5eec3296860b94ac20bb8ed807725b88f6adfab3f343df592afd975f5f86/certifi-2026.11.20-py3-none-any.whl", "7422df25243767b9877031a2248cb14d09ddac9beee846f4cef3d5c9191d488f", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/b1/db/dceb9dd5b231e1da801793f8acc9f3c52a7e1afe40bb1aae37e02b0faad5/cffi-2.1.1-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.whl", "c1453022f490d2459a11819d83ad1d586e9ff65a12ac3e705ffebd46d3685dcf", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/31/7d/164b7ffc8624fe9efb4221bf9af485d5c1e41b9ae118045d2b6dc5457d8b/click-8.5.1-py3-none-any.whl", "8bb5376d2006950386f8c6427613334a2acadc5f559cb80e638d00b4df957e37", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/58/f5/f32332f6ed7c4938c234a69c8a67bb6392fc9923374a7ebc05a405f96d4b/cryptography-51.0.1-cp311-abi3-manylinux2014_x86_64.manylinux_2_17_x86_64.whl", "aed7bd2c5880af4e8dca50e56433c2f796a024fd6320f6eec904e228fccecae9", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/04/4b/29cac41a4d98d144bf5f6d33995617b185d14b22401f75ca86f384e87ff1/h11-0.16.0-py3-none-any.whl", "63cf8bbe7522de3bf65932fda1d9c2772064ffb3dae62d55932da54b31cb6c86", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/7e/f5/f66802a942d491edb555dd61e3a9961140fd64c90bce1eafd741609d334d/httpcore-1.0.9-py3-none-any.whl", "2d400746a40668fc9dec9810239072b40b4484b640a8c38fd654a024c7a1bf55", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/82/c6/dddba524648da23345e446e6413530474e19e44122dba752d34ae7c4ae57/httpx-0.29.0-py3-none-any.whl", "6734dcf742ced6e8018e45d3f9f7728975b6b3e1085a24f3e2c056069d858bd1", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/d2/fd/6668e5aec43ab844de6fc74927e155a3b37bf40d7c3790e49fc0406b6578/httpx_sse-0.4.3-py3-none-any.whl", "0ac1c9fe3c0afad2e0ebb25a934a59f4c7823b60792691f779fad2c5568830fc", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/30/a7/caf58945e4b58d65a2e1600a58874c054186ed409c4ea39de423a0862dcb/idna-3.22-py3-none-any.whl", "31a31af1332d71003834bba75d6ace36b5c68932a27e803d745d3fb0e78988e4", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/5b/a3/d93b3119b46f7ac65ae8d9980f00f87476c432487c6dc9a4dc43d58299f7/interactsh_mcp-0.1.1-py3-none-any.whl", "73ebee1fd12f4e899bd87e103246eb0c3f123b283c138253cdbcfbbd94e9a9c2", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/69/90/f63fb5873511e014207a475e2bb4e8b2e570d655b00ac19a9a0ca0a385ee/jsonschema-4.26.0-py3-none-any.whl", "d489f15263b8d200f8387e64b4c3a75f06629559fb73deb8fdfb525f2dab50ce", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/41/45/1a4ed80516f02155c51f51e8cedb3c1902296743db0bbc66608a0db2814f/jsonschema_specifications-2025.9.1-py3-none-any.whl", "98802fee3a11ee76ecaca44429fda8a41bff98b00a0f2838151b113f210cc6fe", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/f5/f4/e58bc33317c92a0203664daaf00bf6f41166cc0149e5d6870a03f7cd004a/mcp-1.30.0-py3-none-any.whl", "666edb5009503e1047c9d60346a756f94b261f05cc2625f23d41c728ffc484d0", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/b6/ae/315bbeee126a769cbde43cf4908acb4b40408d8bf8bbf334dd7368d8dadf/pycparser-3.12-py3-none-any.whl", "a076f3f489b39b43ed13563a1dafe42447445bec2e294154ec5c57fcdda4c85e", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/8a/8c/824a686c4ba815ddb0722f9e66272088bccd4e1ae1d2f7015375e4a4fc7f/pydantic-2.14.4-py3-none-any.whl", "653a2ad9f6d8858529c77c72717d0ea991d6c6837fe683246b2f4b2bbfc3fadc", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/be/5b/897bf2e3cc5f65dc01507d90323c13cab659c0432cc3c70b353e5be40f2f/pydantic_core-2.50.5-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.whl", "470bbc2495367f60d3ca849a8039e4c164701d10637e7743f4427d92651bdb6d", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/d3/35/b4540541f66c9bd9508e44e1147af2032a43bed1f279a696c22dfa4e0e4e/pydantic_settings-2.16.4-py3-none-any.whl", "4847e7bee4579e8cc3c74beb22e462807270811e6aaadb4d07271a481e9daa75", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/50/ca/44de4e75f8aadc457f0634be3b542815078ded46dca30efb960edeecad6e/pyjwt-2.15.1-py3-none-any.whl", "42d59d631f7768a1028a64c7ff581a9bf7519804daf91fc5b6c56e30eec5e193", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/60/d1/38f3a3405989a89ac18390803e70c6ad7c7760da4f9b83cbeca0c44a0c72/python_dotenv-1.2.4-py3-none-any.whl", "42269a8a5b3fd54ffa6f3d84b18abed50064717576b4ecf03dc4a55d8aa04fdc", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/ba/0c/7cac656d268ae5b1c7626759d5481e1235656c6dfd21db32d0c8cdd9f066/python_multipart-0.0.37-py3-none-any.whl", "d5b93904aa435d764f9fe8136daf870671aeaba51655be8c1112131bfe8369cd", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/2c/58/ca301544e1fa93ed4f80d724bf5b194f6e4b945841c5bfd555878eea9fcb/referencing-0.37.0-py3-none-any.whl", "381329a9f99628c9069361716891d34ad94af76e461dcb0335825aecc7692231", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/1d/6d/b26eb1e75395925b3a142ed351cbed2ec8212f5c9d937aee3df32c701baa/rpds_py-2026.9.1-cp312-cp312-manylinux_2_17_x86_64.manylinux2014_x86_64.whl", "addeda51556dac7c1a2f14cda62db8b621cd12afba3091d03a96c72932387eab", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/35/a0/be6debe162562af0b4cfbe5eaf75b153bd506d10bb7027ee5f559718b5aa/sse_starlette-4.0.1-py3-none-any.whl", "6541e721b83e15231fff916d9880249e60a857076ef4366e0006b379584074c5", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/4f/c5/fe416a5a1e7666ad242bfe3fc875a3e0bc41636d0dbe55392ea6cabdda36/starlette-1.11.2-py3-none-any.whl", "90b90d0111f9dee1411d613b4a57efb31e6cd8c3f506efddd5f7b15dd32e1aa1", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/49/d3/b8441a820a491ddfc024b0b0cf0393375b75ea13866d9c66727e54c2fc80/typing_extensions-4.16.0-py3-none-any.whl", "481caa481374e813c1b176ada14e97f1f67a4539ce9cfeb3f350d78d6370c2e8", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/de/0c/ea2544850a7c135e15033a5c7a8e7211136184b7ae63e2239d557c2b3019/typing_inspection-0.4.5-py3-none-any.whl", "bc210535442b39e1bf2805e0c7a17dfd6a4ace760c84c7f7d16245d23a6b1c39", "", "", interactshSite, false},
	{"https://files.pythonhosted.org/packages/0c/91/6f86d2781c752382f77f9b7f1dbbbaafd5172e9cc7b36a9804f99a0d9007/uvicorn-0.58.0-py3-none-any.whl", "438461e63406d4d7688c70cfe5b83ac9bbb3dae0554e653fe4d154c64665603e", "", "", interactshSite, false},
}

// interactshCommand needs the network, so it receives nothing from the
// project, the profile or HOME. --share-net also exposes loopback services.
// The environment is limited by the caller instead of --clearenv, so that an
// operator token never appears in a process argument list.
func interactshCommand(pkg string) []string {
	return []string{"/usr/bin/bwrap", "--unshare-all", "--share-net", "--die-with-parent", "--new-session",
		"--setenv", "PATH", "/usr/bin", "--setenv", "HOME", "/tmp", "--tmpfs", "/tmp", "--dev", "/dev", "--proc", "/proc",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--symlink", "usr/bin", "/bin",
		"--ro-bind-try", "/etc/resolv.conf", "/etc/resolv.conf", "--ro-bind-try", "/etc/hosts", "/etc/hosts",
		"--ro-bind", pkg, "/tool", "--chdir", "/tmp", "/tool/bin/python3.12", "-IB", "-m", "interactsh_mcp.server"}
}

// interactshEnvironment passes only the operator's own server settings.
func interactshEnvironment() []string {
	env := []string{}
	for _, name := range []string{"INTERACTSH_SERVER", "INTERACTSH_TOKEN"} {
		if v := os.Getenv(name); v != "" && !strings.ContainsAny(v, "\x00\r\n") {
			env = append(env, name+"="+v)
		}
	}
	return env
}
