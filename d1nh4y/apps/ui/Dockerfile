FROM node:20-alpine

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm install

COPY . .

ENV VITE_POLICY_SERVICE_URL=http://localhost:8080

EXPOSE 5173

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

