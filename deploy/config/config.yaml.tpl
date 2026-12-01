server:
  host: "0.0.0.0"
  port: "8080"
  mode: "release"

database:
  host: "${DB_HOST}"
  port: ${DB_PORT}
  user: "${DB_USER}"
  password: "${DB_PASSWORD}"
  dbname: "${DB_NAME}"
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600

redis:
  addr: "${REDIS_ADDR}"
  password: "${REDIS_PASSWORD}"
  db: 0
  pool_size: 10
  min_idle_conns: 2
  dial_timeout: 5s
  read_timeout: 5s
  write_timeout: 5s

minio:
  host: "${MINIO_HOST}"
  port: ${MINIO_PORT}
  user: "${MINIO_ROOT_USER}"
  password: "${MINIO_ROOT_PASSWORD}"
  bucket: "${MINIO_BUCKET}"
  use_ssl: false
  public_url: "${MINIO_PUBLIC_URL}"

jwt:
  secret: "${JWT_SECRET}"
  expire_time: 168
  issuer: "ktya-blog"

log:
  level: "info"
  filename: "logs/app.log"
  max_size: 100
  max_backups: 3
  max_age: 7
  compress: true

email:
  host: "${SMTP_HOST}"
  port: ${SMTP_PORT}
  username: "${SMTP_USERNAME}"
  password: "${SMTP_PASSWORD}"
  from_name: "${SMTP_FROM_NAME}"

register:
  default_role_key: "${DEFAULT_ROLE_KEY}"
