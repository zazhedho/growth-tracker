# syntax=docker/dockerfile:1

# The build output is platform-independent JavaScript, so it builds natively without QEMU.
FROM --platform=$BUILDPLATFORM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --ignore-scripts
COPY . .
# Next.js bakes rewrites and NEXT_PUBLIC_* values into the build output.
ARG BACKEND_URL=http://backend:8080
ARG NEXT_PUBLIC_GOOGLE_CLIENT_ID=
ENV BACKEND_URL=$BACKEND_URL NEXT_PUBLIC_GOOGLE_CLIENT_ID=$NEXT_PUBLIC_GOOGLE_CLIENT_ID NEXT_TELEMETRY_DISABLED=1
RUN npm test && npm run build

FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
ARG BACKEND_URL=http://backend:8080
ARG NEXT_PUBLIC_GOOGLE_CLIENT_ID=
ENV BACKEND_URL=$BACKEND_URL NEXT_PUBLIC_GOOGLE_CLIENT_ID=$NEXT_PUBLIC_GOOGLE_CLIENT_ID
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
COPY --from=build --chown=node:node /app/public ./public
USER node
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:3000/reset-password" || exit 1
CMD ["node", "server.js"]
