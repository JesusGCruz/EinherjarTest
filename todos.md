# Pendientes de EINHERJARTest
> Módulo: Catalogo de Productos
> Fecha de edición: 26 de agosto 2026 - 01:30

## Limpieza para antes del miercoles 26 de agosto
- [x] Separar completamente el modulo de auth
    + [x] Agregar `withAuth` en el wire general
    + [x] Descomentar los mw
- [x] Documentar un poco
- [x] Hacer funcionar lo que ya está (no agregar nada nuevo)
- [x] Limpiar los *todos* que quedarán innecesarios con la limpieza de service
- [x] Hacer pruebas de funcionalidad
- [ ] Eliminar código no utilizado

## Correcciones despues del miercoles 26
- [ ] Solo debe existir un wire, que es el de raiz en internal
- [ ] La tabla de la db es innecesaria, puedo obtener y guardar todo directamente de MinIO
- [ ] 

### Errores encontrados en la release/0.1.0
- [x] List products regresa un array a secas, debería regresar un `ProductList`.
- [x] Solo deberían ser 2 handler (eliminar handle/catalog y pasarlo a handle/product)


## Intento de Unix
> Haz una sola cosa y hazla bien

- [x] Se harán 3 services, no uno por repositorio, será uno por funcionalidad:
    + [x] products -> encargado de las operaciones de los productos (sin imagenes, solo su repo)
    + [x] image -> encargado de las imagenes, utiliza los 3 repos
        - image_db -> para los datos de la imagen
        - image_sm -> para los urls de la imagen como tal
        - product -> para verificar si el producto al que será asignada la imagen existe
    + [x] list -> tambien usa los 3 repos, pero será el encargado de unir las 3 consultas para listar todos los datos necesarios.

## Products
- [x] Corregir (cambió la db) (otra vez 😈): 
    + [x] List
    + [x] Get
    + [x] Update
    + [x] Delete

## Images
- [x] Agregar los métodos necesarios para insertar en la db
- [x] Implementar `ImageDB` en las capas superiores a *repository*
- [ ] Cambiar el status a las imagenes ya guardadas.
- [x] Agregar el tiempo de expiración de los urls generados.
- [ ] Exportar y quitar el uso de `objectExists` en *repository*, las validaciones son en *service*.

## DB
- [x] Ya que *FK* de products --> images está al revés, un producto puede tener varías imágenes (de frente, de espalda, etc.) no solo **una** como se pensó inicialmente.
- [x] Agregar otro `id` para images, uno que referencie al objeto y otro al registro en la db.
- [x] Investigar la query (`SELECT`) para listar los productos y ponerles todas sus images relacionadas.

## Auth
- [x] Como usar el módulo de auth
- [x] Como implementarlo
- [ ] Aprender JWT
- [ ] Implementar auth-jwt (bien)
- [ ] Corregir el error del orden de los mw

## Preguntas al Teach Lead
- Estructura del proyecto, dondé va el config, un config por módulo o uno general.
- Si la arquitectura que tengo ahorita está más o menos bien.
- Como voy a confirmar que la subida de un archivo a minio fue exitosa, comprobar que exista el objeto cuando el url expire o crear un segundo endpoint tipo `/confirm`.
- El bucket será privado, no? :p
- Dondé estarán los contenedores de PostgreSQL y MinIO?
- Como mantengo separado pero unido MinIO y la BD (si la idea que estoy usando esta "bien").
- Como implemento `worker`, para crear: 
    + Una tarea que despues de que expire el *url Put* de `MinIO` valide si sí se subió algo.
        - En caso de que sí: actualice el `status` de la db de **PENDING** a **CONFIRMED**.
        - En caso de que no: borre el registro de la db.
    + Una tarea para eliminar los los objectos que sí se subieron a `MinIO`, pero no tienen registro en la db (objetos huerfanos).


