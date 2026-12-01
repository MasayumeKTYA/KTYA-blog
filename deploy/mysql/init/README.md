# MySQL 初始化目录

容器首次启动（`deploy/mysql/data` 为空）时，会按文件名顺序执行本目录下的 `.sql` 文件。

## 首次部署

从旧服务器导出数据库，放到本目录：

```bash
mysqldump -u root -p \
  --single-transaction --routines --triggers --no-tablespaces \
  --default-character-set=utf8mb4 \
  ktya_blog > 00_schema.sql
```

说明：

- 不要加 `--databases`，否则 dump 里会带 `CREATE DATABASE`，与容器已创建的库冲突。
- 导出后把 `00_schema.sql` 放到 `deploy/mysql/init/` 再执行 `./deploy.sh up`。
- 如果旧库还有软删除列、孤儿数据等问题，先导入，再单独执行修复脚本：

```bash
docker compose --env-file .env -f docker-compose.yml exec -T mysql \
  sh -c 'exec mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$MYSQL_DATABASE"' \
  < ../go-backend/migrations/001_fix_schema.sql
```

- 本目录只在空数据目录时生效，之后重启不会重复执行。
