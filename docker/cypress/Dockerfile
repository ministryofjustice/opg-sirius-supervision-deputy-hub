FROM cypress/included:16.7.0@sha256:83cbe9429f642537260ecb496867f344103402dc6991fac4bccfe1a3abdf24bf

WORKDIR /root

RUN npm install "cypress-failed-log@2.9.2"
RUN npm install axe-core
RUN npm install cypress-axe
RUN npm install "@cypress/grep@7.0.0"

ENV CYPRESS_VIDEO=false
ENV CYPRESS_baseUrl=http://deputy-hub:8888

COPY cypress.config.js .
COPY cypress cypress
