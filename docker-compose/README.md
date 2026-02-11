# RDS API Example


**Note:**
Migrator will use ssh key to transfer image through SFTP, place correct key in `etc/slurm.key`. `docker-compose.rclone.yaml` will mount this key 
into rclone container.

## RDS Iamge Resource

1. login as Admin

    ```bash
    TOKEN=`curl -s -X 'POST' \
    'http://127.0.0.1:8084/iam/api/v1/admin/login' \
    -H 'accept: application/json' \
    -H 'Content-Type: application/json' \
    -d '{
    "account": "admin@ci.asus.com",
    "password": "admin"
    }' | jq -r .token`
    ```

2. Create Image Resource

    a. Create Image Resource

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f
    RESOURCE_ID=`curl -s -X 'POST' \
    http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resource \
    -H 'accept: application/json' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' \
    -d '{
    "name": "MyResource",
    "description": "MyDescription",
    "provider": "slurm",
    "scheme": "crm",
    "type": "image",
    "uri": "crm://test/alpine:v1",
    "expiredAt": "2026-02-24T17:30:10.062+08:00"
    }'| jq -r .id`
    ```

    b. Check Status

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f
    curl -s -X 'GET' \
    http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resources \
    -H 'accept: application/json' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' | jq .
    ```

3. Sync Image

    a. Prepare Image on Docker registry
    ```bash
    # Get digest from arch dynamically
    ARCH=$(uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/')
    DIGEST=$(docker manifest inspect alpine:latest | jq -r ".manifests[] | select(.platform.architecture == \"${ARCH}\") | .digest")

    # Get amd64 image digest
    DIGEST=$(docker manifest inspect alpine:latest | jq -r '.manifests[] | select(.platform.architecture == "amd64") | .digest')

    # Get arm64 image digest
    DIGEST=$(docker manifest inspect alpine:latest | jq -r '.manifests[] | select(.platform.architecture == "arm64") | .digest')

    docker exec -i docker docker pull alpine@$DIGEST
    IMAGE_ID=$(docker exec -i docker docker images -q)
    docker exec -i docker docker tag $IMAGE_ID 172.40.205.0:80/test/alpine:v1
    docker exec -i docker docker push 172.40.205.0:80/test/alpine:v1
    ```


    b. Execute Sync

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f
    
    curl -s -X 'POST' \
    "http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resource/$RESOURCE_ID/sync" \
    -H 'accept: */*' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN"
    ```

4. Delete Image Resource

    ```bash
    curl -X 'DELETE' \
    "http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resource/$RESOURCE_ID" \
    -H 'accept: */*' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN"
    ```


## RDS Data Resource

1. login as Admin

    ```bash
    TOKEN=`curl -s -X 'POST' \
    'http://127.0.0.1:8084/iam/api/v1/admin/login' \
    -H 'accept: application/json' \
    -H 'Content-Type: application/json' \
    -d '{
    "account": "admin@ci.asus.com",
    "password": "admin"
    }' | jq -r .token`
    ```

2. Create Data Resource

    a. Create Data Resource

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f
    BUCKET_NAME=test2
    FOLDER_NAME=test
    DATASET_URI=$BUCKET_NAME/$FOLDER_NAME
    RESOURCE_ID=`curl -s -X 'POST' \
    http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resource \
    -H 'accept: application/json' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' \
    -d "{
        \"name\": \"MyData\",
        \"provider\": \"slurm\",
        \"scheme\": \"dss-public\",
        \"type\": \"dataset\",
        \"uri\": \"$DATASET_URI\",
        \"expiredAt\": \"2027-02-10T16:00:00.000Z\"
    }"| jq -r .id`
    ```

    b. Check Status

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f
    curl -s -X 'GET' \
    http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resources \
    -H 'accept: application/json' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' | jq .
    ```


3. Sync Data

    a. Prepare Data
    ```bash
    BUCKET_NAME=test2
    FOLDER_NAME=test

    docker exec -ti rclone mkdir -p /mnt/exchange/14735dfa-5553-46cc-b4bd-405e711b223f/$BUCKET_NAME/$FOLDER_NAME
    docker exec -ti rclone touch /mnt/exchange/14735dfa-5553-46cc-b4bd-405e711b223f/$BUCKET_NAME/$FOLDER_NAME/abc
    docker exec -ti rclone tree /mnt/exchange/14735dfa-5553-46cc-b4bd-405e711b223f/

    ```

    b. Execute Sync

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f
    
    curl -s -X 'POST' \
    "http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resource/$RESOURCE_ID/sync" \
    -H 'accept: */*' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN"
    ```


4. Delete Data Resource

    ```bash
    curl -X 'DELETE' \
    "http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/resource/$RESOURCE_ID" \
    -H 'accept: */*' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN"


## RDS Job Task

1. login as Admin

    ```bash
    TOKEN=`curl -s -X 'POST' \
    'http://127.0.0.1:8084/iam/api/v1/admin/login' \
    -H 'accept: application/json' \
    -H 'Content-Type: application/json' \
    -d '{
    "account": "admin@ci.asus.com",
    "password": "admin"
    }' | jq -r .token`
    ```


2. Create Task Flavor
    
    ```bash
    curl -X 'POST' \
    'http://127.0.0.1:8108/rds/api/v1/admin/flavor' \
    -H 'accept: application/json' \
    -H 'Content-Type: application/json' \
    -H "Authorization: Bearer $TOKEN" \
    -d '{
    "name": "MyFlavor",
    "metadata": {
        "nodes": "2",
        "cpus_per_task": 1,
        "memory_per_cpu": 64,
        "gpus_per_node": 0,
        "partition": "normal"
    },
    "provider": "slurm"
    }'    
    ```

    ```bash
    curl -X 'GET' \
    'http://127.0.0.1:8108/rds/api/v1/admin/flavors?limit=100&offset=0' \
    -H 'accept: application/json' \
    -H "Authorization: Bearer $TOKEN"
    ```


3. Create Task

    ```bash
    PROJECT_ID=14735dfa-5553-46cc-b4bd-405e711b223f

    RESOURCE_IMAGE_ID=aba28e9e-2f78-4d26-9177-2a1d962ff6a4
    RESOURCE_DATA_ID=ac30e3e8-f876-4caa-8e6b-dd52b9a21fc6
    FLAVOR_ID=7a9715fd-c34a-4f4e-87de-7bb98c90f0f1
    
    TASK_ID=`curl -s -X 'POST' \
    "http://127.0.0.1:8108/rds/api/v1/project/$PROJECT_ID/task" \
    -H 'accept: application/json' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' \
    -d "{
            \"name\": \"my_task\",
            \"provider\": \"slurm\",
            \"flavorId\": \"$FLAVOR_ID\",
            \"mountPaths\": [
                {
                    \"resourceId\": \"$RESOURCE_DATA_ID\",
                    \"path\": \"/data\"
                },
                {
                    \"resourceId\": \"$RESOURCE_IMAGE_ID\"
                }
            ],
            \"outputMountPaths\": [
                \"/out\"
            ],
            \"environments\": [],
            \"skeletonType\": \"singularity\",
            \"command\": \"date\"
    }" | jq -r .id`
    ```

    ```bash
    curl -s -X 'GET' \
    'http://127.0.0.1:8108/rds/api/v1/admin/tasks?limit=100&offset=0' \
    -H 'accept: application/json' \
    -H "Authorization: Bearer $TOKEN" | jq .
    ```

    ```bash
    curl -X 'DELETE' \
    "http://127.0.0.1:8108/rds/api/v1/admin/task/$TASK_ID" \
    -H 'accept: */*' \
    -H "Authorization: Bearer $TOKEN"
    ```

4. Lauch Job from a Task

    ```bash
    curl -s -X 'POST' \
    "http://127.0.0.1:8108/rds/api/v1/admin/task/$TASK_ID/job" \
    -H 'accept: application/json' \
    -H 'Content-Type: application/json' \
    -H "Authorization: Bearer $TOKEN" \
    -d '{
        "scheme": "dss-public"
    }'
    ```

    ```bash
    curl -s -X 'GET' \
    "http://127.0.0.1:8108/rds/api/v1/admin/task/$TASK_ID/jobs?limit=100&offset=0" \
    -H 'accept: application/json' \
    -H "Authorization: Bearer $TOKEN" 
    ```

    ```bash
    curl -X 'DELETE' \
    "http://127.0.0.1:8108/rds/api/v1/admin/task/$TASK_ID/job/e0874a12-fa6b-4b3a-b451-685f6894f680" \
    -H 'accept: */*' \
    -H 'X-Namespace: public' \
    -H "Authorization: Bearer $TOKEN" 
    ```