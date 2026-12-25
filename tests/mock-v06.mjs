// Mock v0.5: provedor OpenAI-compatível com atraso (prova paralelismo)
// + API do GitHub fake. Uso: node tests/mock-v05.mjs [porta]
import http from "node:http";

const port = Number(process.argv[2] || 18099);
export const stats = { starts: [], ends: [], maxConcurrent: 0, current: 0, github: [] };

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function reply(res, content, toolCalls) {
  const msg = { role: "assistant", content: content || "" };
  if (toolCalls) msg.tool_calls = toolCalls;
  res.writeHead(200, { "Content-Type": "application/json" });
  res.end(JSON.stringify({
    choices: [{ message: msg }],
    usage: { prompt_tokens: 100, completion_tokens: 50 },
  }));
}

const server = http.createServer(async (req, res) => {
  let body = "";
  req.on("data", (c) => (body += c));
  req.on("end", async () => {
    const url = req.url;
    // ---- GitHub mock ----
    if (url.startsWith("/github/")) {
      stats.github.push(req.method + " " + url);
      const auth = req.headers.authorization || "";
      if (url === "/github/user" && req.method === "GET") {
        if (!auth.includes("token-mock")) { res.writeHead(401); return res.end("{}"); }
        res.writeHead(200, { "Content-Type": "application/json" });
        return res.end(JSON.stringify({ login: "nick-mock" }));
      }
      if (url === "/github/user/repos" && req.method === "POST") {
        const data = JSON.parse(body || "{}");
        res.writeHead(201, { "Content-Type": "application/json" });
        return res.end(JSON.stringify({
          html_url: "https://github.com/nick-mock/" + (data.name || "repo"),
          clone_url: process.env.MOCK_CLONE_URL || "https://github.com/nick-mock/repo.git",
        }));
      }
      if (/^\/github\/repos\/[^/]+\/[^/]+\/pulls$/.test(url) && req.method === "POST") {
        res.writeHead(201, { "Content-Type": "application/json" });
        return res.end(JSON.stringify({ html_url: "https://github.com/nick-mock/repo/pull/1" }));
      }
      res.writeHead(404); return res.end("{}");
    }
    if (url === "/stats") {
      res.writeHead(200, { "Content-Type": "application/json" });
      return res.end(JSON.stringify(stats));
    }
    if (url.includes("/fail/")) {
      res.writeHead(429, { "Content-Type": "application/json" });
      return res.end(JSON.stringify({ error: { message: "rate limit (mock)" } }));
    }
    if (url.startsWith("/search")) {
      res.writeHead(200, { "Content-Type": "text/html" });
      return res.end("<html><body><a class='result-link' href=\"https://example.com/guia\">Guia Mock de Testes</a><td class='result-snippet'>Guia de testes do mock.</td></body></html>");
    }
    if (url.startsWith("/pagina")) {
      res.writeHead(200, { "Content-Type": "text/html" });
      return res.end("<html><body><h1>Pagina local mock</h1></body></html>");
    }
    if (url === "/update.json") {
      res.writeHead(200, { "Content-Type": "application/json" });
      return res.end(JSON.stringify({ version: "v9.9.9", url: "https://example.com" }));
    }
    // ---- Provedor mock ----
    if (url.includes("/chat/completions") || url.endsWith("/v1")) {
      let data = {};
      try { data = JSON.parse(body || "{}"); } catch {}
      const msgs = data.messages || [];
      const allText = msgs.map((m) => typeof m.content === "string" ? m.content : "").join("\n");
      const hasToolResult = msgs.some((m) => m.role === "tool");
      stats.current++;
      stats.maxConcurrent = Math.max(stats.maxConcurrent, stats.current);
      stats.starts.push(Date.now());
      try {
        // Falha proposital pra testar isolamento (modelo "falha")
        if ((data.model || "").includes("quebrado")) {
          res.writeHead(500, { "Content-Type": "application/json" });
          return res.end(JSON.stringify({ error: "modelo quebrado (mock)" }));
        }
        if ((data.model || "").includes("falha")) {
          await sleep(300);
          res.writeHead(500, { "Content-Type": "application/json" });
          return res.end(JSON.stringify({ error: "mock fora do ar" }));
        }
        await sleep(/PROGRAMADOR|DESIGNER|LÍDER|TESTADOR|PESQUISADOR|Sintetize pra pessoa/.test(allText) ? 900 : 200); // equipe: atraso prova paralelismo
        if (allText.includes("Sintetize pra pessoa usuária")) {
          return reply(res, "Síntese da equipe: o site foi criado, o visual definido e os testes conferidos. Arquivo principal: index.html.");
        }
        if (allText.includes("PROGRAMADOR") && !hasToolResult) {
          return reply(res, "", [{
            id: "call_1", type: "function",
            function: {
              name: "write_file",
              arguments: JSON.stringify({
                path: "index.html",
                content: "<!DOCTYPE html>\n<html lang=\"pt-BR\"><head><meta charset=\"utf-8\"><title>Site de IA</title><style>body{background:#0d0f12;color:#fff;font-family:system-ui}h1{font-size:48px}</style></head><body><h1>Inteligência Artificial</h1><p>Site criado pela equipe do FreeCode.</p></body></html>\n",
              }),
            },
          }]);
        }
        if (allText.includes("PROGRAMADOR") && hasToolResult) {
          return reply(res, "Criei o index.html completo do site de IA (estrutura, título e estilo base).");
        }
        if (allText.includes("DESIGNER")) {
          return reply(res, "Visual definido: fundo escuro #0d0f12, título gigante, contraste alto e espaçamento generoso. CSS pronto pra aplicar no index.html.");
        }
        if (allText.includes("LÍDER")) {
          return reply(res, "Plano: 1) Programador cria index.html. 2) Designer define o visual. 3) Testador confere o arquivo e os testes.");
        }
        if (allText.includes("TESTADOR")) {
          return reply(res, "Conferi o projeto: estrutura ok, nenhum teste automatizado encontrado pra rodar; index.html deve ser validado no navegador.");
        }
        if (allText.includes("PESQUISADOR")) {
          return reply(res, "Pesquisa: sites de IA usam hero grande, prova social e CTA claro. Fontes: exemplo.com.");
        }


        // ---- Comportamentos v0.6 (IDE/canvas/memória/assistente) ----
        if (allText.includes("editor de código do FreeCode")) {
          const last = [...msgs].reverse().find((m) => m.role === "user");
          const lt = typeof last?.content === "string" ? last.content : "";
          if (lt.includes("Elemento clicado na prévia")) {
            const m = lt.match(/----- arquivo atual -----\n([\s\S]*?)\n----- fim do arquivo -----/);
            let html = m ? m[1] : "<html><body><h1>Site</h1></body></html>";
            html = html.replace("<h1>", '<h1 style="color:#7ee2a0">');
            return reply(res, html);
          }
          const m = lt.match(/----- trecho selecionado -----\n([\s\S]*?)\n----- fim do trecho -----/);
          if (m) return reply(res, m[1].replace("Olá", "Olá editado pela IA"));
          const f = lt.match(/----- arquivo atual -----\n([\s\S]*?)\n----- fim do arquivo -----/);
          if (f) return reply(res, f[1] + "\n// editado pela IA (mock)\n");
          return reply(res, "// editado pela IA (mock)");
        }
        if (allText.includes("Monte o fluxo pra esta tarefa")) {
          return reply(res, JSON.stringify({
            name: "Fluxo mock da IA",
            nodes: [
              { id: "n1", type: "agent", label: "Planejar", role: "lider", prompt: "Planeje a tarefa" },
              { id: "n2", type: "approval", label: "Aprovar plano", role: "lider", prompt: "Aprovar pra seguir" },
              { id: "n3", type: "agent", label: "Executar", role: "programador", prompt: "Execute a tarefa" },
              { id: "n4", type: "review", label: "Revisar", role: "testador", prompt: "Confira o resultado" },
            ],
            edges: [ { from: "n1", to: "n2" }, { from: "n2", to: "n3" }, { from: "n3", to: "n4" } ],
          }));
        }
        if (allText.includes("Você é o REVISOR deste fluxo")) {
          return reply(res, "APROVADO — resultado conferido pelo revisor mock.");
        }
        if (allText.includes("nó \"") || allText.includes("Tarefa geral do fluxo")) {
          return reply(res, "Parte do fluxo concluída pelo agente mock, com resumo pro próximo nó.");
        }
        if (allText.includes("rotina agendada")) {
          return reply(res, "Rotina executada pelo mock: tudo conferido, nenhuma pendência.");
        }
        if (allText.includes("ASSISTENTE ESPECIALISTA ATIVO")) {
          const m = allText.match(/ASSISTENTE ESPECIALISTA ATIVO: ([^(]+)\(/);
          return reply(res, "Respondendo como especialista ativo: " + (m ? m[1].trim() : "assistente") + ".");
        }
        // ---- Comportamentos clássicos (suítes antigas) ----
        {
          const lastUser = [...msgs].reverse().find((m) => m.role === "user");
          const lastText = typeof lastUser?.content === "string" ? lastUser.content : JSON.stringify(lastUser?.content || "");
          const toolText = msgs[msgs.length - 1]?.role === "tool" ? String(msgs[msgs.length - 1].content) : "";
          const tc = (name, args) => reply(res, "", [{ id: "call_c", type: "function",
            function: { name, arguments: JSON.stringify(args) } }]);
          if (allText.includes("MODO PLAN")) {
            return reply(res, "Plano: 1. criar o arquivo hello.txt com a saudação. 2. conferir o resultado. Quando quiser que eu execute, digite /start (ou clique em Começar).");
          }
          if (msgs[msgs.length - 1]?.role === "tool") {
            if (toolText.includes("Guia Mock")) return reply(res, "Achei na web: Guia Mock de Testes (https://example.com/guia).");
            if (/rede local|bloquead/i.test(toolText)) return reply(res, "Não consegui ler: endereço de rede local bloqueado por segurança.");
            if (toolText.includes("conteudo secreto")) return reply(res, "A nota diz: conteudo secreto da nota.");
            return reply(res, "Pronto! Resultado da ferramenta confirmado: " + toolText.slice(0, 120));
          }
          if (/edite o arquivo hello/.test(lastText)) return tc("edit_file", { path: "hello.txt", old_text: "Olá do FreeCode!", new_text: "Olá editado do FreeCode!" });
          if (/crie o arquivo|criar o arquivo/.test(lastText) || lastText.includes("Execute agora o plano")) return tc("write_file", { path: "hello.txt", content: "Olá do FreeCode!\n" });
          if (lastText.includes("guarde na memoria") || lastText.includes("guarde na memória")) {
            return tc("memory_add", { title: "Segredo do projeto", body: "conteudo secreto da memoria", tags: ["segredo"] });
          }
          if (lastText.includes("o que tem na memoria") || lastText.includes("o que tem na memória")) {
            if (allText.includes("conteudo secreto da memoria")) return reply(res, "Na memória: conteudo secreto da memoria.");
            return tc("memory_search", { query: "segredo" });
          }
          if (lastText.includes("o que tem na nota")) {
            if (lastText.includes("conteudo secreto")) return reply(res, "A nota diz: conteudo secreto da nota.");
            return tc("read_file", { path: "nota.txt" });
          }
          if (lastText.includes("quais regras")) return reply(res, /capitao|capitão/.test(allText)
            ? "Estou seguindo as regras do projeto: chamar você de capitao." : "Sem regras especiais.");
          if (lastText.includes("qual skill")) return reply(res, "Estou seguindo a skill ativa indicada nas instruções.");
          if (lastText.includes("pesquise na web")) return tc("web_search", { query: "testes" });
          if (lastText.includes("leia a pagina local")) return tc("web_fetch", { url: "http://127.0.0.1:18099/pagina" });
          if (/rode os testes|testes do projeto/i.test(lastText)) return tc("run_command", { command: "echo testes-ok" });
          if (lastText.includes("rode o comando")) return tc("run_command", { command: "echo comando-rodou" });
          if (lastText.includes("print") || lastText.includes("imagem")) {
            return reply(res, JSON.stringify(msgs).includes("image_url")
              ? "Vi a imagem que você mandou." : "Esse modelo não enxerga imagem.");
          }
          if (/^(oi|olá|ola)\b/i.test(lastText.trim())) return reply(res, "Olá do modelo mock! Tudo bem por aqui.");
        }
        return reply(res, "Resposta do modelo mock (" + (data.model || "?") + ").");
      } finally {
        stats.current--;
        stats.ends.push(Date.now());
      }
    }
    res.writeHead(404); res.end("{}");
  });
});
server.listen(port, "127.0.0.1", () => console.log("mock v0.6 em http://127.0.0.1:" + port));
