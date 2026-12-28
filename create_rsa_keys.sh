ssh-keygen -t rsa -P "" -b 2048 -m PEM -f jwt.rsa.private.pem
ssh-keygen -e -m PEM -f jwt.rsa.private.pem > jwt.rsa.public.pem