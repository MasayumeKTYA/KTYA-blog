FROM nginx:1.27-alpine

COPY frontend/admin.nginx.conf /etc/nginx/conf.d/default.conf
COPY artifacts/admin/ /usr/share/nginx/html/

EXPOSE 80
