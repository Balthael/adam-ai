// Installed by Adam-AI. Offers Adam's MCP tools only to adam-orchestrator.
// Permission rules already deny them to other agents, but a project's own
// settings can lift those rules; this hook applies after them.
const owned = /^adam_(user_(engram|codegraph|playwright|burp|interactsh)|(engram|codegraph|playwright)_[0-9a-f]{12})_/

export default {
  id: "adam.mcp-guard",
  async setup(ctx: any) {
    await ctx.session.hook("context", async (context: any) => {
      if (context.agent === "adam-orchestrator") return
      for (const name of Object.keys(context.tools)) if (owned.test(name)) delete context.tools[name]
    })
  },
}
