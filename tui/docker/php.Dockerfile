# The PHP version follows the php requirement in the repository's composer.json, and PHPUnit the version in its
# composer.lock. PHPUnit is the release phar, so the image doesn't need the repository's vendor/.
FROM php:8.5-cli

ADD --chmod=755 --checksum=sha256:260c6fb64aa6172a42f3b72e382441b8d80ed19d2e976bb7da0bed92c9deaaf0 \
    https://phar.phpunit.de/phpunit-13.4.8.phar /usr/local/bin/phpunit
