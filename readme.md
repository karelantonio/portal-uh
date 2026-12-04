# portal-uh

Super pequeña utilidad para iniciar, salir y consultar la sesión actual
en la red de MATCOM. Posiblemente sea mejor solo acceder desde la web,
pero es más divertido no hacerlo.

En esencia es solamente enviar las peticiones pertinentes a
`https://portal(.)uh(.)cu(:)8000/api/captiveportal/access/`, información
la cuál se obtuvo muy descaradamente leyendo los logs del navegador.

# Uso

Para instalar basta correr:

```bash
make portal-uh
make install # Esto como superusuario
```

Y para correrlo basta hacer:

```bash
# Para crear sesión
portal-uh -login

# Para cerrar la sesión
portal-uh -logout

# O nada para consultar la sesión
portal-uh
```

# Otros detalles

De más está decir que este (mini) programa es software libre; no provee
ningún tipo de garantía ni me hace responsable de bloqueos temporales,
permanentes, o algún otro tipo de daño directo, derivado o implicado por
su uso. Aún así su lectura, copia, modificación, redistribución es
permitida.
