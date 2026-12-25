#!/usr/bin/env node
// Mock MCP stdio: ferramenta echo, pra testes de UI.
import readline from "node:readline";
const rl = readline.createInterface({ input: process.stdin });
rl.on("line", (line) => {
  let msg;
  try { msg = JSON.parse(line); } catch { return; }
  const send = (result) => process.stdout.write(JSON.stringify({ jsonrpc: "2.0", id: msg.id, result }) + "\n");
  if (msg.method === "initialize") {
    send({ protocolVersion: "2024-11-05", capabilities: {}, serverInfo: { name: "mock", version: "1.0" } });
  } else if (msg.method === "tools/list") {
    send({ tools: [{ name: "echo", description: "Repete o texto", inputSchema: { type: "object", properties: { text: { type: "string" } } } }] });
  } else if (msg.method === "tools/call") {
    send({ content: [{ type: "text", text: "eco: " + (msg.params?.arguments?.text || "") }] });
  } else if (msg.id !== undefined) {
    send({});
  }
});
