import { Plugin } from "@opencode/plugin"
import { agent, binding, directory, emptyProposalInput, proposalProof, tool } from "./operator.ts"

// OpenCode 2.4.3 repairs `additionalProperties: false` by removing unknown
// keys before execution. An empty bound advertises the same contract without
// allowing that repair to turn a rejected invocation into a fresh proposal.
const schema = () => ({ type: "object", properties: {}, maxProperties: 0 })
const inputSchema = {
  "~standard": {
    version: 1 as const,
    vendor: "adam-document",
    jsonSchema: { input: schema, output: schema },
    validate: (value: unknown) => emptyProposalInput(value)
      ? { value } : { issues: [{ message: "Document proposal takes no arguments" }] },
  },
}

export default Plugin.define({
  id: "adam.document",
  async setup(ctx) {
    if (ctx.app.version !== "2.4.3" || ctx.location.directory !== directory || ctx.location.workspaceID !== undefined)
      return
    await ctx.session.hook("context", async context => {
      if (context.agent !== agent) delete context.tools[tool]
    })
    await ctx.tool.transform(editor => {
      if (editor.get(tool)) throw Error("Document proposal tool already registered")
      editor.add({
        name: tool,
        description: "Request human selection of a synthetic document. Takes no arguments and never opens or saves evidence.",
        input: inputSchema,
        options: { codemode: false },
        async execute(input, context) {
          if (context.agent !== agent || !emptyProposalInput(input) || context.codemode)
            throw Error("Document proposal unavailable")
          const session = await ctx.session.get({ sessionID: context.sessionID })
          if (!session || session.id !== context.sessionID || session.parentID || session.agent !== agent ||
              session.location.directory !== directory || session.location.workspaceID !== undefined ||
              session.projectID !== ctx.location.project.id) throw Error("Document proposal unavailable")
          await ctx.permission.assert({
            sessionID: context.sessionID, agent: context.agent,
            source: { type: "tool", messageID: context.messageID, id: context.id },
            action: tool, resources: ["proposal"], save: [],
          })
          const proof = proposalProof(binding(), context.sessionID, context.messageID, context.id)
          return {
            content: "Document association requested. Nothing has been selected or saved.",
            // This is host result metadata, not text, a receipt, or approval.
            metadata: { adamDocumentProposal: proof },
          }
        },
      })
    })
  },
})
