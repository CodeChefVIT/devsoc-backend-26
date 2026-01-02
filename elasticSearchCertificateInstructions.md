# Certificates Setup

---

## 1. Prepare the Certificates Folder:

```bash
# Go to your project root
devsoc-backend-26

# Create the folder to store certificates
mkdir -p ./elasticsearch/certs
cd ./elasticsearch/certs
```

## 2. Generate Certificate Authority (CA files):

```bash
docker run --rm -v $PWD:/usr/share/elasticsearch/config/certs docker.elastic.co/elasticsearch/elasticsearch:9.2.3 \
  /bin/bash -c "elasticsearch-certutil ca --out /usr/share/elasticsearch/config/certs/elastic-ca.p12 --pass '<password>'"
```
replace \<password> with password of your choice

## 3. Generate Server Certificate:

```bash
docker run --rm -v $PWD:/usr/share/elasticsearch/config/certs docker.elastic.co/elasticsearch/elasticsearch:9.2.3 \
  /bin/bash -c "elasticsearch-certutil cert \
    --ca /usr/share/elasticsearch/config/certs/elastic-ca.p12 \
    --ca-pass <ca password> \
    --out /usr/share/elasticsearch/config/certs/elastic-certificates.p12 \
    --pass '<certificate password>' \
    --name elasticsearch-node"
```
- replace \<password> with password u set b4 for the CA
- replace \<certificate password> with password u want for the certificate

## 4. Verification baby:

```bash
ls -l
# Should show:
# elastic-ca.p12
# elastic-certificates.p12

# Just to see if docker can read these:
chmod 644 elastic-ca.p12 elastic-certificates.p12
```

---

And finally you will have to do docker compose down and then up to rebuild the shi otherwise cooked