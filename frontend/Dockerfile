FROM node:22-slim AS build
WORKDIR /app
ARG PUBLIC_SITE_URL=https://afrodita-joyeria.com
ENV PUBLIC_SITE_URL=$PUBLIC_SITE_URL
RUN corepack enable
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM public.ecr.aws/lambda/nodejs:22
WORKDIR /app
COPY --from=public.ecr.aws/awsguru/aws-lambda-adapter:0.8.4 /lambda-adapter /opt/extensions/lambda-adapter
COPY --from=build /app/build ./build
COPY --from=build /app/node_modules ./node_modules
COPY --from=build /app/package.json ./package.json
ENV NODE_ENV=production
ENV PORT=3000
CMD ["node", "build"]
