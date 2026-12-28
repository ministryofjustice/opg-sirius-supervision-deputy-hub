FROM cypress/included:16.6.0@sha256:725d0cdb3c5cc8b4ac91ab046a928b387e3d78268002998894c7abf0a3dfbc97

WORKDIR /root

RUN npm install "cypress-failed-log@2.9.2"
RUN npm install axe-core
RUN npm install cypress-axe
RUN npm install "@cypress/grep@7.0.0"

ENV CYPRESS_VIDEO=false
ENV CYPRESS_baseUrl=http://deputy-hub:8888

COPY cypress.config.js .
COPY cypress cypress
