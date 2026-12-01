FROM nginx:1.27-alpine

COPY frontend/blog.nginx.conf /etc/nginx/conf.d/default.conf
COPY artifacts/blog/ /usr/share/nginx/html/

EXPOSE 80
