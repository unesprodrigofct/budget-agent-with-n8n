# Database Migrations

Este diretório contém todos os scripts SQL para criar e gerenciar o schema do banco de dados.

## Estrutura

- `001_create_form_submissions.sql` - Tabela para armazenar submissões de formulários
- `002_create_chat_logs.sql` - Tabela para armazenar logs de conversas
- `003_create_budget_estimations.sql` - Tabela para armazenar estimativas de orçamento

## Execução

As migrations são executadas automaticamente quando a API inicia. Elas são rastreadas em uma tabela `migrations` para evitar re-execução.

### Execução Manual (SQLite)

```bash
cd apis
./run-migrations.sh sqlite:budget.db ./migrations
```

### Execução Manual (MySQL)

```bash
./run-migrations.sh "mysql://user:password@localhost:3306/budget_db" ./migrations
```

## Convenção de Nomenclatura

Cada arquivo de migration segue o padrão:
- `NNN_description.sql` onde NNN é um número sequencial

Isso garante que as migrations sejam executadas em ordem.

## Adicionando Novas Migrations

1. Crie um novo arquivo com o próximo número sequencial
2. Escreva o SQL com comentários explicativos
3. Quando a API iniciar, a migration será executada automaticamente
4. Para rodar manualmente: `./run-migrations.sh`

## Status das Migrations

Para ver quais migrations foram executadas:

```bash
# SQLite
sqlite3 budget.db "SELECT name FROM migrations ORDER BY executed_at;"

# MySQL
mysql -u user -p database_name -e "SELECT name FROM migrations ORDER BY executed_at;"
```

## Troubleshooting

Se uma migration falhar:

1. Verifique a sintaxe SQL no arquivo
2. Consulte os logs da API para a mensagem de erro específica
3. Corrija o arquivo SQL
4. Remova a entrada da tabela `migrations` se necessário para re-executar:
   ```bash
   sqlite3 budget.db "DELETE FROM migrations WHERE name = '001_create_form_submissions.sql';"
   ```
