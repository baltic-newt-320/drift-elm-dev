#!/bin/bash

this_dir=$(realpath $(dirname ${0}))
cd "${this_dir}"
make rebuild
exact_tag=$(git describe --exact-match --tags HEAD -- 2>/dev/null)
tag_stat=$?

if git diff-index --quiet HEAD --; then
    if [ $tag_stat = 0 ]; then
        version="${exact_tag}"
    else
        version=$(git rev-parse --short HEAD)
    fi
else
    version=$(git rev-parse --short HEAD)-dev
fi

mkdir openmw-validator-${version}
mv -v openmw-validator-* openmw-validator*.exe openmw-validator-${version}/
zip -r openmw-validator-${version}.zip openmw-validator-${version}/
make clean
