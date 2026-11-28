# Lo que Theros importa de este repositorio (Theros main b89bcf71, 2026-11-28)

Además de pkg/:

1. platform/ (módulo propio de Theros) importa host, host/serve, contexts/parties (raíz, application,
   domain, infrastructure), contexts/security (raíz, application, contracts, domain),
   contexts/geography/infrastructure y contexts/exports/infrastructure.
2. Una prueba escrita a mano importa contexts/parties.
3. El código generado sólo importa pkg/; lo vigila measure/imports.go.
4. El medidor y el extractor leen el fuente de contexts/<ctx>/ desde una copia fijada. Si contexts/
   pasa a un repositorio privado, Theros necesita acceso de lectura, también desde su CI.
5. El CI de Theros clona karpo-fw-go sin secreto porque es público.

Consecuencia para el plan: si parties, security, geography, exports y host se van al ERP privado,
platform/ de Theros deja de compilar sin credencial. Hay que proponer opciones (qué contextos son
del framework, o acceso de lectura) como decisión de Javier.
