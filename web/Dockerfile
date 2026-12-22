FROM node:24-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
ARG VITE_API_BASE_URL=http://localhost:8080
ARG VITE_STATIC_DEMO=false
ARG VITE_BASE_PATH=/
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL
ENV VITE_STATIC_DEMO=$VITE_STATIC_DEMO
RUN npm run lint && npm run test && npm run build -- --base=$VITE_BASE_PATH

FROM nginx:1.30.9-alpine3.24-slim
RUN apk upgrade --no-cache busybox busybox-binsh libcrypto3 libssl3 ssl_client zlib
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
