FROM nginx:1.25-alpine

# Rimuove la configurazione predefinita che mostra la pagina "Welcome to nginx!"
RUN rm /etc/nginx/conf.d/default.conf

# Copia la nostra configurazione personalizzata
COPY conf/nginx.conf /etc/nginx/nginx.conf