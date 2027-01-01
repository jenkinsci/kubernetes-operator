#!/bin/bash
set -eo pipefail

echo "Running lock_released_after_failure e2e test..."

[[ "${DEBUG}" ]] && set -x

# set current working directory to the directory of the script
cd "$(dirname "$0")"

docker_image=$1

if ! docker inspect ${docker_image} &> /dev/null; then
    echo "Image '${docker_image}' does not exists"
    false
fi

JENKINS_HOME="$(pwd)/jenkins_home"
BACKUP_DIR="$(pwd)/backup"
RESTORE_FOLDER="$(pwd)/restore"
mkdir -p ${BACKUP_DIR}
mkdir -p ${RESTORE_FOLDER}
mkdir -p ${JENKINS_HOME}/jobs/some-job
echo 2 > ${JENKINS_HOME}/jobs/some-job/nextBuildNumber

# Create an instance of the container under testing, do not wait long for a lock left behind
cid="$(docker run -e BACKUP_RETRY_COUNT=1 -e BACKUP_RETRY_INTERVAL=1 -e RESTORE_RETRY_COUNT=1 -e RESTORE_RETRY_INTERVAL=1 -e JENKINS_HOME=${JENKINS_HOME} -v ${JENKINS_HOME}:${JENKINS_HOME}:ro -e BACKUP_DIR=${BACKUP_DIR} -v ${BACKUP_DIR}:${BACKUP_DIR}:rw -v ${RESTORE_FOLDER}:${RESTORE_FOLDER}:rw -d ${docker_image})"
echo "Docker container ID '${cid}'"

# Remove test directory and container afterwards
trap "docker rm -vf $cid > /dev/null;rm -rf ${BACKUP_DIR};rm -rf ${RESTORE_FOLDER};rm -rf ${JENKINS_HOME}" EXIT

failed=0

expect_failure() {
    local name="$1"
    shift
    if "$@"; then
        echo "FAIL: ${name} should fail"
        failed=1
    fi
    if docker exec ${cid} ls /tmp | grep '_is_running'; then
        echo "FAIL: ${name} left its lock file behind"
        failed=1
    fi
}

expect_success() {
    local name="$1"
    shift
    if ! "$@"; then
        echo "FAIL: ${name} should succeed"
        docker logs --tail 5 ${cid}
        failed=1
    fi
}

backup="docker exec ${cid} /home/user/bin/backup.sh"
restore="docker exec -e JENKINS_HOME=${RESTORE_FOLDER} ${cid} /home/user/bin/restore.sh"

echo "Create a good backup to restore from"
${backup} 10

echo "Backup into a missing directory, then retry with the directory in place"
backup_missing_dir="docker exec -e BACKUP_DIR=${BACKUP_DIR}/missing ${cid} /home/user/bin/backup.sh"
expect_failure "backup into a missing directory" ${backup_missing_dir} 1
expect_success "backup retry" ${backup} 1

echo "Backup that cannot be moved to its final name, then retry"
mkdir -p ${BACKUP_DIR}/2.tar.zstd/2.tar.zstd
expect_failure "backup that cannot be moved" ${backup} 2
if ls ${BACKUP_DIR} | grep 'tmp'; then
    echo "FAIL: failed backup left its temp directory behind"
    failed=1
fi
rm -r ${BACKUP_DIR}/2.tar.zstd
expect_success "backup retry after failed move" ${backup} 2

echo "Restore a missing backup, then retry with the backup in place"
expect_failure "restore of a missing backup" ${restore} 3
cp ${BACKUP_DIR}/10.tar.zstd ${BACKUP_DIR}/3.tar.zstd
expect_success "restore retry" ${restore} 3

echo "Restore a corrupt backup, then retry with a good one"
echo "not an archive" > ${BACKUP_DIR}/4.tar.zstd
expect_failure "restore of a corrupt backup" ${restore} 4
cp ${BACKUP_DIR}/10.tar.zstd ${BACKUP_DIR}/4.tar.zstd
expect_success "restore retry after corrupt backup" ${restore} 4

[[ ${failed} -eq 0 ]] || exit 1
echo PASS
