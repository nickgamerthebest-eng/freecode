# Segurança

Achou uma vulnerabilidade? **Não abra issue pública com detalhes exploráveis.**

Use a aba **Security → Report a vulnerability** deste repositório (relato privado do GitHub). A gente responde por lá.

Boas práticas do projeto:
- Segredos ficam só no computador do usuário, protegidos, e nunca são enviados ao modelo.
- O gateway e o daemon escutam só em `127.0.0.1` por padrão.
- Ações destrutivas ou externas sempre pedem aprovação.
