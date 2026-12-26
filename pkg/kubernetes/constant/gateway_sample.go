package constant

const FixtureGateway = `
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata: {name: alfa, namespace: edge}
spec:
  listeners:
  - {name: plain, protocol: HTTP, port: 80}
  - name: bravo
    protocol: HTTPS
    port: 8443
    hostname: bravo.example
    tls: {certificateRefs: [{name: bravo-secret}]}
  - name: charlie
    protocol: HTTPS
    port: 443
    hostname: '*.charlie.example'
    tls: {certificateRefs: [{name: charlie-secret, namespace: vault}]}
  - name: delta
    protocol: TLS
    port: 443
    hostname: delta.example
    tls: {mode: Passthrough}
`

const FixtureGatewayRoute = `
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: echo, namespace: work}
spec:
  hostnames: [echo.charlie.example]
  parentRefs:
  - {name: alfa, namespace: edge, sectionName: charlie}
  - {name: local}
`

const FixtureServedCertificate = `
apiVersion: cert-manager.io/v1
kind: Certificate
metadata: {name: bravo, namespace: edge}
spec:
  secretName: bravo-secret
  dnsNames: [bravo.example]
  issuerRef: {name: alfa}
`
