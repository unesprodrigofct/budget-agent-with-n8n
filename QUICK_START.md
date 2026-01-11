# Quick Start - Home Renovation Budget System

## ⚡ Início Rápido (5 minutos)

### 1️⃣ Iniciar o Servidor

```bash
cd /home/rsilva/projects/budget-agent-with-n8n
python -m src.main
```

Você verá:
```
 * Running on http://0.0.0.0:5000
```

### 2️⃣ Acessar o Formulário

Abra no navegador:
```
http://localhost:5000/forms/home-renovation.html
```

### 3️⃣ Preencher e Enviar

1. Preencha os campos obrigatórios:
   - Título do Projeto
   - Selecione pelo menos 1 cômodo
   - Selecione pelo menos 1 tipo de trabalho
   - Qualidade
   - Timeline
   - Nome, Email

2. Clique em "Enviar Formulário"

3. Você receberá um orçamento com:
   - ID do Orçamento
   - Total em R$
   - Datas disponíveis
   - Itens de linha detalhados

### 4️⃣ Testar a API

```bash
python scripts/test_home_renovation.py
```

## 📊 Exemplo de Fluxo

### Entrada (Formulário)
```
Projeto: Renovação da Cozinha
Cômodos: Cozinha, Banheiro
Trabalhos: Pintura, Piso, Bancadas
Qualidade: Premium
Timeline: 2-4 semanas
```

### Saída (Orçamento)
```json
{
  "budget_id": "BDG_ABC123",
  "total": 6037.50,
  "available_dates": [
    {
      "start_date": "2024-01-22",
      "end_date": "2024-02-05",
      "duration_days": 14
    }
  ]
}
```

## 🔗 Endpoints Principais

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| POST | `/webhook/home-renovation` | Submeter formulário |
| GET | `/budget/{id}` | Obter orçamento |
| GET | `/budgets` | Listar orçamentos |
| GET | `/forms` | Listar formulários |
| GET | `/health` | Verificar saúde |

## 💾 Banco de Dados

Localização:
```
/home/rsilva/projects/budget-agent-with-n8n/data/budget_agent.db
```

Tabelas:
- `LK_FORMS` - Formulários
- `LK_BUDGETS_ORDERS` - Orçamentos
- `LK_CONTRACTS` - Contratos

## 🧪 Teste Rápido com cURL

```bash
curl -X POST http://localhost:5000/webhook/home-renovation \
  -H "Content-Type: application/json" \
  -d '{
    "projectTitle": "Teste",
    "rooms": ["Kitchen"],
    "workTypes": ["Painting"],
    "quality": "standard",
    "timeline": "flexible",
    "name": "Teste",
    "email": "teste@test.com",
    "submittedAt": "2024-01-15T10:00:00Z"
  }'
```

## 📱 Integração com n8n

1. No n8n, crie um webhook POST
2. Copie a URL do webhook
3. Atualize em `forms/home-renovation.html`:
   ```javascript
   const response = await fetch('https://seu-n8n.com/webhook/xxx', {
   ```
4. Pronto! Agora o n8n receberá os orçamentos

## 🐛 Troubleshooting

### Erro: "Connection refused"
```bash
# Verifique se o servidor está rodando
curl http://localhost:5000/health
```

### Erro: "Database is locked"
```bash
# Reinicie o servidor
# Ctrl+C para parar
# python -m src.main para iniciar novamente
```

### Erro: "Invalid JSON"
```bash
# Verifique se o Content-Type é application/json
# Verifique se o JSON é válido
```

## 📚 Documentação Completa

Para mais detalhes, consulte:
- `HOME_RENOVATION_SETUP.md` - Guia completo
- `IMPLEMENTATION_SUMMARY.md` - Resumo técnico

## ✅ Checklist

- [ ] Servidor iniciado
- [ ] Formulário acessível
- [ ] Teste de submissão funcionando
- [ ] Orçamento gerado com sucesso
- [ ] Banco de dados criado
- [ ] API respondendo corretamente
- [ ] Integração com n8n configurada

## 🎯 Próximos Passos

1. Testar com dados reais
2. Integrar com n8n
3. Configurar notificações por email
4. Adicionar autenticação
5. Criar dashboard

---

**Pronto para começar!** 🚀
