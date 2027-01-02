# Changelog

## [1.134.1](https://github.com/dodopayments/dodopayments-go/compare/v1.134.0...v1.134.1) (2027-01-02)


### Bug Fixes

* **api:** Blocklist.Customers.Notes.New and Update take a BlockedCustomerNoteRequestParam with Note. Before, they took a NoteRequestParam with Text, and the API refused each request with a 422 ([ef4f679](https://github.com/dodopayments/dodopayments-go/commit/ef4f679d2753d528e59ee32fee43a5a74683cc5d))
* **api:** DigitalProductDelivery of a product has the type ProductDigitalDelivery, with the fields that the API sends: FileName and URL of each file, and Files can be null. Before, it had the fields of an entitlement grant ([ef4f679](https://github.com/dodopayments/dodopayments-go/commit/ef4f679d2753d528e59ee32fee43a5a74683cc5d))
* **api:** the fields of blocklist notes and of the digital delivery of a product ([c5d5b4b](https://github.com/dodopayments/dodopayments-go/commit/c5d5b4b4c1ca0b40c793a38878b68eceedf2f32f))

## [1.134.0](https://github.com/dodopayments/dodopayments-go/compare/v1.133.3...v1.134.0) (2027-01-02)


### Features

* **api:** list, attach and detach the customers of a discount, with Discounts.Customers ([37e7d10](https://github.com/dodopayments/dodopayments-go/commit/37e7d108a16f7315e4cab008b4f17e06e5bf8325))
* **client:** Error has a Code field with the error code of the API, for example NOT_FOUND. It is empty when the response has none ([37e7d10](https://github.com/dodopayments/dodopayments-go/commit/37e7d108a16f7315e4cab008b4f17e06e5bf8325))


### Bug Fixes

* **client:** the X-Stainless-Os header is correct on Windows ([37e7d10](https://github.com/dodopayments/dodopayments-go/commit/37e7d108a16f7315e4cab008b4f17e06e5bf8325))
* **docs:** the samples in the README compile, and CI checks them ([37e7d10](https://github.com/dodopayments/dodopayments-go/commit/37e7d108a16f7315e4cab008b4f17e06e5bf8325))

## [1.133.3](https://github.com/dodopayments/dodopayments-go/compare/v1.133.2...v1.133.3) (2027-01-02)


### Bug Fixes

* **client:** close the response body when the context is canceled while a middleware holds the response ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **client:** escape path parameters, and return an error when one is empty, "." or "..". If you escape IDs yourself before you pass them, stop doing that ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **client:** get each next page of a page number list with the context of the first call. Keep that context open until you have read the last page ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **client:** hide credentials, license keys and the values of webhook headers in debug logs and in DumpRequest and DumpResponse ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **client:** retry after a request timeout. option.WithRequestTimeout limits one attempt. To limit the whole call, use a context with a deadline ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **client:** send the requests for all pages through a custom HTTP client ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **client:** use a Retry-After header only from 0 to 60 seconds, and the normal back-off otherwise ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **webhooks:** accept a signature header that a proxy split or folded, and header names in any casing ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))
* **webhooks:** return nil from AsUnion for an unknown event type. Add a default case to a type switch on it ([9928782](https://github.com/dodopayments/dodopayments-go/commit/99287825026c0c2654d301b0b1a7dfbf0f898ca8))

## [1.133.2](https://github.com/dodopayments/dodopayments-go/compare/v1.133.1...v1.133.2) (2027-01-01)


### Bug Fixes

* **deps:** update tidwall/match to 1.2.3 and tidwall/pretty to 1.3.2. If you call gjson with its `pretty` modifier, it now prints small objects on one line ([e6bed6b](https://github.com/dodopayments/dodopayments-go/commit/e6bed6bd8bbac28e380fcb1b9dae8e0d95c3fe86))

## [1.133.1](https://github.com/dodopayments/dodopayments-go/compare/v1.133.0...v1.133.1) (2027-01-01)


### Bug Fixes

* **auth:** retry the workload identity token exchange on 408, 409 and 429, and follow Retry-After up to 60 seconds ([9a27ba4](https://github.com/dodopayments/dodopayments-go/commit/9a27ba4f1dc416ef030130eb6ebd7b555aea6e8d))


### Documentation

* name security@dodopayments.com in SECURITY.md ([9a27ba4](https://github.com/dodopayments/dodopayments-go/commit/9a27ba4f1dc416ef030130eb6ebd7b555aea6e8d))

## [1.133.0](https://github.com/dodopayments/dodopayments-go/compare/v1.132.0...v1.133.0) (2026-12-31)


### Features

* **api:** trial dates on subscriptions, dispute list filters and network details, Google Pay button style; sync spec to prod 1.129.15 ([7d8da47](https://github.com/dodopayments/dodopayments-go/commit/7d8da47897a4c6cbee906c08e73e34d1ba1dcbb5))

## [1.132.0](https://github.com/dodopayments/dodopayments-go/compare/v1.131.0...v1.132.0) (2026-12-31)


### Features

* **api:** dispute challenge, accept and evidences; stop auto-pagination from skipping the second page ([d6a420f](https://github.com/dodopayments/dodopayments-go/commit/d6a420ff204d619d14531109adbde325d61d7442))
* **api:** object change webhooks, payment cancel, discount reservations and session expire; sync spec to prod 1.128.19 ([9734396](https://github.com/dodopayments/dodopayments-go/commit/9734396e3803e7d6161c8a992f6aac21e70f84cc))
* **api:** object change webhooks, payment cancel, discount reservations and session expire; sync spec to prod 1.128.19 ([1964731](https://github.com/dodopayments/dodopayments-go/commit/196473169e7a60080b55e6dde490a5857191f6f5))

## [1.131.0](https://github.com/dodopayments/dodopayments-go/compare/v1.130.0...v1.131.0) (2026-12-21)


### Features

* **api:** credit auto top-up, manual entitlement grants and usage thresholds; sync spec to prod 1.128.8 ([3210c4c](https://github.com/dodopayments/dodopayments-go/commit/3210c4c3be2b24dacfcda84f90261bcaa514371f))
* **api:** list search, sort and filters, dispute and refund fees; sync spec to prod 1.128.10 ([2608ebf](https://github.com/dodopayments/dodopayments-go/commit/2608ebf7a9a65af988f0e73e5889fe72c2223012))
* **api:** list search, sort and filters, dispute and refund fees; sync spec to prod 1.128.10 ([bd8629b](https://github.com/dodopayments/dodopayments-go/commit/bd8629b2198f26e896a428312d7616901addd688))

## [1.130.0](https://github.com/dodopayments/dodopayments-go/compare/v1.129.0...v1.130.0) (2026-12-18)


### Features

* **api:** credit auto top-up, manual entitlement grants and usage thresholds; sync spec to prod 1.128.8 ([3210c4c](https://github.com/dodopayments/dodopayments-go/commit/3210c4c3be2b24dacfcda84f90261bcaa514371f))
* expose GET /me as client.me.retrieve() ([9bc33ae](https://github.com/dodopayments/dodopayments-go/commit/9bc33ae1e8389997760d74935f1d669fc90cc98b))
* expose GET /me as client.me.retrieve() ([a72c7d2](https://github.com/dodopayments/dodopayments-go/commit/a72c7d2975593d0c6a199a1d62cf739119484d51))

## [1.129.0](https://github.com/dodopayments/dodopayments-go/compare/v1.128.0...v1.129.0) (2026-12-08)


### Features

* **api:** audit logs, catalog translations, brand policies and Ethoca refunds; list query filters sent as repeated keys ([4d01d86](https://github.com/dodopayments/dodopayments-go/commit/4d01d8603ce30284c4cd9ace0922a6a704ef0d74))
* **api:** audit logs, catalog translations, brand policies and Ethoca refunds; list query filters sent as repeated keys ([71296eb](https://github.com/dodopayments/dodopayments-go/commit/71296eb6a7b94c68aeca1f632248c72e636b4008))

## [1.128.0](https://github.com/dodopayments/dodopayments-go/compare/v1.127.0...v1.128.0) (2026-12-08)


### Features

* **client:** send an X-Idempotency-Key with each call that is not a GET ([13ad674](https://github.com/dodopayments/dodopayments-go/commit/13ad6741fe1afadf30bd30fbc651a278493827e5))
* **client:** send an X-Idempotency-Key with each call that is not a GET ([16b22fd](https://github.com/dodopayments/dodopayments-go/commit/16b22fd822cdb382ccefbf96025b03e4b7fd0faa))

## [1.127.0](https://github.com/dodopayments/dodopayments-go/compare/v1.126.0...v1.127.0) (2026-11-16)


### Features

* **api:** trial subscriptions and app installation settings; sync spec to prod 1.124.0 ([ae25eb4](https://github.com/dodopayments/dodopayments-go/commit/ae25eb4e32b2c7c620aa0e91db450244b729ed07))
* **api:** trial subscriptions and app installation settings; sync spec to prod 1.124.0 ([553c1b8](https://github.com/dodopayments/dodopayments-go/commit/553c1b876f9aaa871aff87db0ff4effe235a848b))

## [1.126.0](https://github.com/dodopayments/dodopayments-go/compare/v1.125.0...v1.126.0) (2026-11-10)


### Features

* **api:** billing invoices and upcoming invoice; sync spec to prod 1.122.7 ([718eec4](https://github.com/dodopayments/dodopayments-go/commit/718eec4d2dad8c8b0975b5b468986b0be5b39fb3))
* **api:** billing invoices and upcoming invoice; sync spec to prod 1.122.7 ([9925eb8](https://github.com/dodopayments/dodopayments-go/commit/9925eb878a239659f01d157cebcac2b4db93b57e))

## [1.125.0](https://github.com/dodopayments/dodopayments-go/compare/v1.124.0...v1.125.0) (2026-10-28)


### Features

* **api:** regenerate SDK from latest OpenAPI spec ([9993feb](https://github.com/dodopayments/dodopayments-go/commit/9993feb9204aa741a7ed447a2aa341d0d1807824))
* **api:** regenerate SDK from latest OpenAPI spec ([c0f3e12](https://github.com/dodopayments/dodopayments-go/commit/c0f3e12fbf15437dab2c39c147580c404ee2039b))

## [1.124.0](https://github.com/dodopayments/dodopayments-go/compare/v1.123.0...v1.124.0) (2026-10-28)


### Features

* **api:** regenerate SDK from latest OpenAPI spec ([8ebe3ed](https://github.com/dodopayments/dodopayments-go/commit/8ebe3edc97d1be4f276082bde2f87cf6c6457969))
* **api:** regenerate SDK from latest OpenAPI spec ([549761a](https://github.com/dodopayments/dodopayments-go/commit/549761a8ddc7d41beb35191bc80a569a1dcd51f3))
* **api:** regenerate SDK from latest OpenAPI spec ([2fc79b9](https://github.com/dodopayments/dodopayments-go/commit/2fc79b902d4d1de63e8e7f4f8a38f9260e4a93ce))

## [1.123.0](https://github.com/dodopayments/dodopayments-go/compare/v1.122.0...v1.123.0) (2026-10-24)


### Features

* **api:** translations and locales, addon delete/unarchive, meter update, 3DS payment details ([1ac7a8d](https://github.com/dodopayments/dodopayments-go/commit/1ac7a8d74ff1c4a6fc58b2d6f1aeac5933b9f2c6))
* **api:** translations and locales, addon delete/unarchive, meter update, 3DS payment details ([6053650](https://github.com/dodopayments/dodopayments-go/commit/6053650defba8ef3ac95d7f9a7d3862993146f63))

## [1.122.0](https://github.com/dodopayments/dodopayments-go/compare/v1.121.0...v1.122.0) (2026-10-21)


### Features

* **api:** payment charge type, usage flag and card details, signed invoice link tokens ([d4d4472](https://github.com/dodopayments/dodopayments-go/commit/d4d4472c8c7ed3e6056858367fd1c12eb109fd54))
* **api:** payment charge type, usage flag and card details, signed invoice link tokens ([87f1239](https://github.com/dodopayments/dodopayments-go/commit/87f1239f302db3d00306ec2fb83f7b8f45342d5f))

## [1.121.0](https://github.com/dodopayments/dodopayments-go/compare/v1.120.2...v1.121.0) (2026-10-14)


### Features

* **api:** payment service periods, retry attempts and subscription renewal payment_id ([613c2b9](https://github.com/dodopayments/dodopayments-go/commit/613c2b908c029ea7ddcbd1d28b72a23f5f8962a8))
* **api:** payment service periods, retry attempts and subscription renewal payment_id ([f62f761](https://github.com/dodopayments/dodopayments-go/commit/f62f761346ca407a040c69b822467b58e882d9ef))

## [1.120.2](https://github.com/dodopayments/dodopayments-go/compare/v1.120.1...v1.120.2) (2026-10-09)


### Bug Fixes

* **deps:** upgrade SDK toolchains (pnpm, uv, TypeScript 7, Gradle 9, okhttp 5, zod 4) and stop cursor pagination on done ([b405239](https://github.com/dodopayments/dodopayments-go/commit/b40523926629f00f6918daf9057f3d4f7301fd59))
* **deps:** upgrade SDK toolchains (pnpm, uv, TypeScript 7, Gradle 9, okhttp 5, zod 4) and stop cursor pagination on done ([68d5a93](https://github.com/dodopayments/dodopayments-go/commit/68d5a9355589d5b4d6df95240c6b6252f58e25e6))

## [1.120.1](https://github.com/dodopayments/dodopayments-go/compare/v1.120.0...v1.120.1) (2026-10-09)


### Bug Fixes

* **deps:** refresh generated SDK dependencies and CI action pins ([54e96db](https://github.com/dodopayments/dodopayments-go/commit/54e96dbc75dd7e2de5325f5bf92cfcc2d0758570))
* **deps:** refresh generated SDK dependencies and CI action pins ([8c22b33](https://github.com/dodopayments/dodopayments-go/commit/8c22b3383d9ead8b8b7b1003635ac01918f16692))

## [1.120.0](https://github.com/dodopayments/dodopayments-go/compare/v1.119.0...v1.120.0) (2026-10-06)


### Features

* **api:** change-plan cancel_older_payment_link and return_url ([e2e834c](https://github.com/dodopayments/dodopayments-go/commit/e2e834cea4ef0e24768b0c742f0fe1867c67485e))
* **api:** change-plan cancel_older_payment_link and return_url ([034ffa4](https://github.com/dodopayments/dodopayments-go/commit/034ffa41baa9649e7c974b577e8037bcbdcc92f6))

## [1.119.0](https://github.com/dodopayments/dodopayments-go/compare/v1.118.0...v1.119.0) (2026-10-05)


### Features

* **api:** refund network references and subscription cancelled_by ([bf1de72](https://github.com/dodopayments/dodopayments-go/commit/bf1de724ac732369977be04555558aad7ac25672))
* **api:** refund network references and subscription cancelled_by ([cc226a1](https://github.com/dodopayments/dodopayments-go/commit/cc226a151d9ed978048254ff36aa14699f535066))

## [1.118.0](https://github.com/dodopayments/dodopayments-go/compare/v1.117.0...v1.118.0) (2026-09-25)


### Features

* **api:** add moderation API and multi-subscription payments ([df72f94](https://github.com/dodopayments/dodopayments-go/commit/df72f9491fe5261dd88fa4733dc01ce72b0f1b49))
* **api:** add moderation API and multi-subscription payments ([4b49fea](https://github.com/dodopayments/dodopayments-go/commit/4b49fea683db0ecac726e5575705c98254ff043b))

## [1.116.0](https://github.com/dodopayments/dodopayments-go/compare/v1.115.0...v1.116.0) (2026-09-10)


### Features

* **api:** add customer email logs ([b95910a](https://github.com/dodopayments/dodopayments-go/commit/b95910a964a1bb79a8704e56ba6c15188fae5590))
* **api:** add customer email logs ([c957545](https://github.com/dodopayments/dodopayments-go/commit/c957545999afcc2f41c2ebaa74d1275e67ba4de7))

## [1.114.0](https://github.com/dodopayments/dodopayments-go/compare/v1.113.0...v1.114.0) (2026-08-24)


### Features

* **api:** return checkout handles from subscription change-plan ([c7d95f6](https://github.com/dodopayments/dodopayments-go/commit/c7d95f6ba1dacabcf2221fd56298120986153811))
* **api:** return checkout handles from subscription change-plan ([61737f5](https://github.com/dodopayments/dodopayments-go/commit/61737f525d3e9887dcc937fac60ab5ce5eb87b55))

## [1.112.0](https://github.com/dodopayments/dodopayments-go/compare/v1.111.0...v1.112.0) (2026-08-13)


### Features

* **api:** add subscription pause/unpause ([9f1ec43](https://github.com/dodopayments/dodopayments-go/commit/9f1ec43f06fd9fcae1c358e9dedf485faca440b7))
* **api:** add subscription pause/unpause ([253f243](https://github.com/dodopayments/dodopayments-go/commit/253f2439e6b05d6017469874f950e8c0649741eb))

## [1.110.0](https://github.com/dodopayments/dodopayments-go/compare/v1.109.0...v1.110.0) (2026-07-31)


### Features

* **api:** add payout webhook events and remove payment failure_details ([6955a54](https://github.com/dodopayments/dodopayments-go/commit/6955a54eda0532d6a1c19e3cd1a92164cbd6f371))
* **api:** add payout webhook events and remove payment failure_details ([7517031](https://github.com/dodopayments/dodopayments-go/commit/7517031f042a81d17e313c7be4c7f01e67a55054))

## [1.108.1](https://github.com/dodopayments/dodopayments-go/compare/v1.108.0...v1.108.1) (2026-07-09)


### Bug Fixes

* **api:** add subscription.update_payment_method webhook and payment-method fields ([e947381](https://github.com/dodopayments/dodopayments-go/commit/e947381e7a925987d7109c0de55829e7960bd50d))
* **api:** add subscription.update_payment_method webhook and payment-method fields ([bf2c653](https://github.com/dodopayments/dodopayments-go/commit/bf2c653a9dabf787f2bc14e50b20bcb418707a31))

## [1.107.0](https://github.com/dodopayments/dodopayments-go/compare/v1.106.1...v1.107.0) (2026-07-04)


### Features

* **api:** register Feature/FeatureType models and expose customer entitlement-grants list endpoint ([b6067e8](https://github.com/dodopayments/dodopayments-go/commit/b6067e8861c232801f89c0497b20cebb7810ffe6))
* **api:** register Feature/FeatureType models and expose customer entitlement-grants list endpoint ([27fae04](https://github.com/dodopayments/dodopayments-go/commit/27fae04ea75f9342ca5278ab64291cd6b4f9a28f))

## [1.106.0](https://github.com/dodopayments/dodopayments-go/compare/v1.105.1...v1.106.0) (2026-06-23)


### Features

* **api:** regenerate SDK from latest OpenAPI spec ([984ca17](https://github.com/dodopayments/dodopayments-go/commit/984ca17d5abec41a07120ecdd9eaeeb80a73a049))
* **api:** regenerate SDK from latest OpenAPI spec ([7fcc577](https://github.com/dodopayments/dodopayments-go/commit/7fcc5775b806ad2808030c6f08c72e2a8834298f))

## [1.105.1](https://github.com/dodopayments/dodopayments-go/compare/v1.105.0...v1.105.1) (2026-06-18)


### Bug Fixes

* **pagination:** stop cursor auto-pagination dropping pages ([093e12d](https://github.com/dodopayments/dodopayments-go/commit/093e12d6e58f697ed0bc1bcd3f24db8ba5b396a0))
* **pagination:** stop cursor auto-pagination dropping pages ([7dc531c](https://github.com/dodopayments/dodopayments-go/commit/7dc531cc6bec8f149077fb8431db3410719960a4))


### Chores

* restore release-please-owned files from main ([6c67288](https://github.com/dodopayments/dodopayments-go/commit/6c6728835e6d82439ecc3c417e8c70db0514d9be))

## [1.105.0](https://github.com/dodopayments/dodopayments-go/compare/v1.104.0...v1.105.0) (2026-06-16)


### Features

* **api:** add tax_id_business_name and tax_id_format_name to CalculateSessionResponse ([fe43695](https://github.com/dodopayments/dodopayments-go/commit/fe4369588eecc5cd42c24f28b080d6f7a9fe27a8))

## [1.103.0](https://github.com/dodopayments/dodopayments-go/compare/v1.102.1...v1.103.0) (2026-06-13)


### Features

* **spec:** update OpenAPI to 1.104.0 — product localized prices ([c41dd26](https://github.com/dodopayments/dodopayments-go/commit/c41dd2688fe5afa21814d8445b4767570542dba8))
* **spec:** update OpenAPI to 1.104.0 — product localized prices ([cbb76eb](https://github.com/dodopayments/dodopayments-go/commit/cbb76eba99dbde616f67cb79da3a3c67ba27108a))
* **spec:** update OpenAPI to 1.104.0 — product localized prices ([#208](https://github.com/dodopayments/dodopayments-go/issues/208)) ([c41dd26](https://github.com/dodopayments/dodopayments-go/commit/c41dd2688fe5afa21814d8445b4767570542dba8))

## [1.99.1](https://github.com/dodopayments/dodopayments-go/compare/v1.99.0...v1.99.1) (2026-06-01)


### Features

* **api:** regenerate SDK from latest OpenAPI spec ([215c0ee](https://github.com/dodopayments/dodopayments-go/commit/215c0ee04e4c7d5714acbf01917403db67a304a8))


### Chores

* release 1.99.1 ([d6d66f6](https://github.com/dodopayments/dodopayments-go/commit/d6d66f636466aed3654c88692813aa2c899c5b14))

## 1.99.0 (2026-05-21)

Full Changelog: [v1.98.0...v1.99.0](https://github.com/dodopayments/dodopayments-go/compare/v1.98.0...v1.99.0)

### Features

* **api:** fixed a breaking modal change ([578de0e](https://github.com/dodopayments/dodopayments-go/commit/578de0e66e51e5695124578d71d3c88fbe7d8cf6))
* **api:** stainless fixes ([44d5102](https://github.com/dodopayments/dodopayments-go/commit/44d51020be98ff93e5e2fd477d3da4f9ae8dbb04))
* **api:** updated openapi spec to v1.99.0 and added missing endpoints as well ([c6dd63c](https://github.com/dodopayments/dodopayments-go/commit/c6dd63cbf0a471c8950b44805bcfc0fa142f9612))

## 1.98.0 (2026-05-14)

Full Changelog: [v1.97.3...v1.98.0](https://github.com/dodopayments/dodopayments-go/compare/v1.97.3...v1.98.0)

### Features

* **api:** manual updates ([d7d64cd](https://github.com/dodopayments/dodopayments-go/commit/d7d64cd670e611368887654c4b1ac410f5f0c711))
* **api:** updated openapi spec to 1.98.0 ([3b62b8c](https://github.com/dodopayments/dodopayments-go/commit/3b62b8c6100e3f67d9ce2c8d6300394c43ec9f33))

## 1.97.3 (2026-05-12)

Full Changelog: [v1.97.2...v1.97.3](https://github.com/dodopayments/dodopayments-go/compare/v1.97.2...v1.97.3)

### Features

* **api:** updated openapi spec to v1.97.10 ([be4ad18](https://github.com/dodopayments/dodopayments-go/commit/be4ad18d647e8fc68f7b9c564893915945a5c587))


### Bug Fixes

* **go:** avoid panic when http.DefaultTransport is wrapped ([d66a52c](https://github.com/dodopayments/dodopayments-go/commit/d66a52c89806989fa12e9aaeadce9e2dd3122497))


### Chores

* **internal:** codegen related update ([aa87526](https://github.com/dodopayments/dodopayments-go/commit/aa87526f4478dfa90fe108da90623551e2fdfa20))
* **internal:** codegen related update ([7735a8f](https://github.com/dodopayments/dodopayments-go/commit/7735a8ffb70324fa9d355a3e26c9591673beafc6))
* redact api-key headers in debug logs ([8a7fa01](https://github.com/dodopayments/dodopayments-go/commit/8a7fa01799b58f0fbbc46581ddcc4cf04e437c4b))

## 1.97.2 (2026-05-07)

Full Changelog: [v1.97.1...v1.97.2](https://github.com/dodopayments/dodopayments-go/compare/v1.97.1...v1.97.2)

### Chores

* **internal:** codegen related update ([b37e83c](https://github.com/dodopayments/dodopayments-go/commit/b37e83c5de5a2f2cf817391cb79f291084f1528e))

## 1.97.1 (2026-05-04)

Full Changelog: [v1.97.0...v1.97.1](https://github.com/dodopayments/dodopayments-go/compare/v1.97.0...v1.97.1)

### Features

* **api:** update openapi spec ([8bbef8a](https://github.com/dodopayments/dodopayments-go/commit/8bbef8a1c78e1aa35144dc5ce8ccc084d911dc58))


### Chores

* avoid embedding reflect.Type for dead code elimination ([5b8ce2b](https://github.com/dodopayments/dodopayments-go/commit/5b8ce2bbbb888cdef17ca229f6801e9b8f0312be))

## 1.97.0 (2026-04-30)

Full Changelog: [v1.96.0...v1.97.0](https://github.com/dodopayments/dodopayments-go/compare/v1.96.0...v1.97.0)

### Features

* **api:** added more models to make the dx easy ([d5dae55](https://github.com/dodopayments/dodopayments-go/commit/d5dae558d26efa366dc25482842045c89eaf4281))
* **api:** updated openapi spec to v1.97.5 ([bc88be3](https://github.com/dodopayments/dodopayments-go/commit/bc88be3bf3cb95ab5ce69c66b37c8760f573d33e))

## 1.96.0 (2026-04-28)

Full Changelog: [v1.95.1...v1.96.0](https://github.com/dodopayments/dodopayments-go/compare/v1.95.1...v1.96.0)

### Features

* **go:** add default http client with timeout ([e9a1b49](https://github.com/dodopayments/dodopayments-go/commit/e9a1b498e559654d238f05fcbe38618c1c6cc824))
* support setting headers via env ([a97703f](https://github.com/dodopayments/dodopayments-go/commit/a97703f3375ff3c3e9ed59091c27fceea852069b))


### Chores

* **internal:** codegen related update ([7c64d56](https://github.com/dodopayments/dodopayments-go/commit/7c64d56ad976619620eb56ee2288ce15225049b5))
* **internal:** codegen related update ([c7c508f](https://github.com/dodopayments/dodopayments-go/commit/c7c508fe4968dcb5accb4228cab799cfcb3dbdcd))
* **internal:** more robust bootstrap script ([8a58c80](https://github.com/dodopayments/dodopayments-go/commit/8a58c806671e30ff669f4b70fd39470852af0573))

## 1.95.1 (2026-04-18)

Full Changelog: [v1.95.0...v1.95.1](https://github.com/dodopayments/dodopayments-go/compare/v1.95.0...v1.95.1)

### Chores

* **tests:** bump steady to v0.22.1 ([561f3d1](https://github.com/dodopayments/dodopayments-go/commit/561f3d1f1ef26c8698f911c6c2d09d4c784eaf2f))

## 1.95.0 (2026-04-14)

Full Changelog: [v1.94.0...v1.95.0](https://github.com/dodopayments/dodopayments-go/compare/v1.94.0...v1.95.0)

### Features

* **api:** update openapi spec to v1.95.3 ([902b5f7](https://github.com/dodopayments/dodopayments-go/commit/902b5f737608ef7b6d77c54ab73f9230d979c126))

## 1.94.0 (2026-04-08)

Full Changelog: [v1.93.0...v1.94.0](https://github.com/dodopayments/dodopayments-go/compare/v1.93.0...v1.94.0)

### Features

* **api:** updated openapi spec to v1.94.2 ([8157766](https://github.com/dodopayments/dodopayments-go/commit/81577662737743dc7e7c2f434a20f71970773c38))

## 1.93.0 (2026-04-01)

Full Changelog: [v1.92.1...v1.93.0](https://github.com/dodopayments/dodopayments-go/compare/v1.92.1...v1.93.0)

### Features

* **api:** updated openapi spec to v1.93.0 ([445329b](https://github.com/dodopayments/dodopayments-go/commit/445329b17611f39041f0ee30def3a882fc514ef2))


### Chores

* **ci:** support opting out of skipping builds on metadata-only commits ([711b530](https://github.com/dodopayments/dodopayments-go/commit/711b530b9ec98bf9e3d7990ee6067ee223cc839d))
* **tests:** bump steady to v0.20.1 ([b813110](https://github.com/dodopayments/dodopayments-go/commit/b8131106b841650547ac1b0bfc4f3b370e4ae757))
* **tests:** bump steady to v0.20.2 ([9e0b8e4](https://github.com/dodopayments/dodopayments-go/commit/9e0b8e428fe9e295cb7c321a8e0edc864052f1ba))

## 1.92.1 (2026-03-27)

Full Changelog: [v1.92.0...v1.92.1](https://github.com/dodopayments/dodopayments-go/compare/v1.92.0...v1.92.1)

### Features

* **internal:** support comma format in multipart form encoding ([4102970](https://github.com/dodopayments/dodopayments-go/commit/41029703ff1de102c391e4448d98fc579b2e986d))


### Bug Fixes

* prevent duplicate ? in query params ([a739b19](https://github.com/dodopayments/dodopayments-go/commit/a739b19bc8aaaa559d572226fd43c3f7d5169f79))


### Chores

* remove unnecessary error check for url parsing ([efdaca3](https://github.com/dodopayments/dodopayments-go/commit/efdaca38203932ffb3e5613289678dae226454a7))

## 1.92.0 (2026-03-25)

Full Changelog: [v1.88.0...v1.92.0](https://github.com/dodopayments/dodopayments-go/compare/v1.88.0...v1.92.0)

### Features

* **api:** manual updates ([e8457f4](https://github.com/dodopayments/dodopayments-go/commit/e8457f45742f6d70e7748c609c4b4119b55b5676))
* **api:** updated openapi spec to v1.92.3 ([16cc05d](https://github.com/dodopayments/dodopayments-go/commit/16cc05d5b7edcc8bd281d05f4ae29bf282f719f1))

## 1.88.0 (2026-03-25)

Full Changelog: [v1.87.2...v1.88.0](https://github.com/dodopayments/dodopayments-go/compare/v1.87.2...v1.88.0)

### Features

* **api:** added cancel change plan endpoint ([c68fcd0](https://github.com/dodopayments/dodopayments-go/commit/c68fcd0c2e4a49de783365397339719c3df0aa84))
* **api:** updated openapi spec to 1.92.1 ([6488e1c](https://github.com/dodopayments/dodopayments-go/commit/6488e1c853a738de75980ebec8261a94d2bbe677))


### Chores

* **ci:** skip lint on metadata-only changes ([b9c8ecf](https://github.com/dodopayments/dodopayments-go/commit/b9c8ecf993428da20107c660342123ffce5cfab1))
* **internal:** update gitignore ([ff8922e](https://github.com/dodopayments/dodopayments-go/commit/ff8922ef1851077ca3f7cbbf6a0d92480d137e4c))
* **tests:** bump steady to v0.19.7 ([be6f87f](https://github.com/dodopayments/dodopayments-go/commit/be6f87f41eb75a1c9939abc286131b17f688ff37))

## 1.87.2 (2026-03-21)

Full Changelog: [v1.87.1...v1.87.2](https://github.com/dodopayments/dodopayments-go/compare/v1.87.1...v1.87.2)

### Chores

* **ci:** skip uploading artifacts on stainless-internal branches ([9d75464](https://github.com/dodopayments/dodopayments-go/commit/9d75464f29400fffabad5a37140b7a65535f9db9))
* **internal:** codegen related update ([90c95f5](https://github.com/dodopayments/dodopayments-go/commit/90c95f55844c2f81d65e4af3d6f9a244ec00255b))
* **internal:** minor cleanup ([b59dde1](https://github.com/dodopayments/dodopayments-go/commit/b59dde149662b6e042e13399ddccc59e63feede5))
* **internal:** tweak CI branches ([0f0e330](https://github.com/dodopayments/dodopayments-go/commit/0f0e3301cd590a647aa973e0972291a8282a20c7))
* **internal:** use explicit returns ([65fc75d](https://github.com/dodopayments/dodopayments-go/commit/65fc75dc4de7a0ede17bd230836ed62ab10de839))
* **internal:** use explicit returns in more places ([464cb5c](https://github.com/dodopayments/dodopayments-go/commit/464cb5cde9353c917b8609e494acb8949c0e3bd5))
* **tests:** bump steady to v0.19.4 ([239c321](https://github.com/dodopayments/dodopayments-go/commit/239c321ccf895096691a5a64fd71409fa622e31b))
* **tests:** bump steady to v0.19.5 ([0e4ec1c](https://github.com/dodopayments/dodopayments-go/commit/0e4ec1c7f385c45b46af8081f8fdb0fcc906526a))


### Refactors

* **tests:** switch from prism to steady ([d3fac9d](https://github.com/dodopayments/dodopayments-go/commit/d3fac9da5345e1617ebb7da281e490fa7e3063d8))

## 1.87.1 (2026-03-06)

Full Changelog: [v1.87.0...v1.87.1](https://github.com/dodopayments/dodopayments-go/compare/v1.87.0...v1.87.1)

### Chores

* **internal:** codegen related update ([dec84ff](https://github.com/dodopayments/dodopayments-go/commit/dec84ffac33ed28612f5cbe25c1b0dc53ea133ea))
* **test:** do not count install time for mock server timeout ([78b6475](https://github.com/dodopayments/dodopayments-go/commit/78b6475bcad991327af554fca637c5d4ec7c3732))

## 1.87.0 (2026-03-05)

Full Changelog: [v1.86.1...v1.87.0](https://github.com/dodopayments/dodopayments-go/compare/v1.86.1...v1.87.0)

### Features

* **api:** updated openapi spec to v1.87.0 ([4faeba2](https://github.com/dodopayments/dodopayments-go/commit/4faeba261e75d4ca8a36316a8815194fa0be4f2a))

## 1.86.1 (2026-03-03)

Full Changelog: [v1.86.0...v1.86.1](https://github.com/dodopayments/dodopayments-go/compare/v1.86.0...v1.86.1)

### Chores

* **internal:** codegen related update ([59043e4](https://github.com/dodopayments/dodopayments-go/commit/59043e4f2b4b402f6846033444c763d05b3531a1))
* **tests:** update webhook tests ([55559b4](https://github.com/dodopayments/dodopayments-go/commit/55559b42a7fb29cfb973342dc676921f895ce35c))

## 1.86.0 (2026-03-01)

Full Changelog: [v1.84.1...v1.86.0](https://github.com/dodopayments/dodopayments-go/compare/v1.84.1...v1.86.0)

### Features

* **api:** added more models ([82a6784](https://github.com/dodopayments/dodopayments-go/commit/82a6784048dcb3ab8f2bcc97089965c0c503a1cb))
* **api:** updated to openapi spec v1.86.0 ([bed333b](https://github.com/dodopayments/dodopayments-go/commit/bed333b13ae6dba61cec7c8ddafec0569154e080))

## 1.84.1 (2026-02-26)

Full Changelog: [v1.84.0...v1.84.1](https://github.com/dodopayments/dodopayments-go/compare/v1.84.0...v1.84.1)

### Chores

* **internal:** move custom custom `json` tags to `api` ([2f4529f](https://github.com/dodopayments/dodopayments-go/commit/2f4529ff33db79f5fc8db08dac1154c4eb439dca))

## 1.84.0 (2026-02-20)

Full Changelog: [v1.81.0...v1.84.0](https://github.com/dodopayments/dodopayments-go/compare/v1.81.0...v1.84.0)

### Features

* **api:** updated openapi spec to v1.84.0 ([ee04b02](https://github.com/dodopayments/dodopayments-go/commit/ee04b028bb625e3a1d971c3c29c447fc4255d01e))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([c9f8a85](https://github.com/dodopayments/dodopayments-go/commit/c9f8a8577f549b979519df3078eec9b4f9df3b4a))


### Chores

* **internal:** codegen related update ([373eb5a](https://github.com/dodopayments/dodopayments-go/commit/373eb5ade521a9ba759c5f34cec04a7d7ef5f109))
* update mock server docs ([682f344](https://github.com/dodopayments/dodopayments-go/commit/682f3447efefde7c26fcbc003080af77ccdbfcdb))

## 1.81.0 (2026-02-06)

Full Changelog: [v1.78.0...v1.81.0](https://github.com/dodopayments/dodopayments-go/compare/v1.78.0...v1.81.0)

### Features

* **api:** updated openapi spec to v1.81.0 ([6748fcd](https://github.com/dodopayments/dodopayments-go/commit/6748fcddb517b921d93561ec0b61622f306b827c))


### Chores

* **internal:** codegen related update ([a3e8402](https://github.com/dodopayments/dodopayments-go/commit/a3e84024c8e40e2dea933f2e903b0cd1c29a9305))

## 1.78.0 (2026-02-02)

Full Changelog: [v1.75.1...v1.78.0](https://github.com/dodopayments/dodopayments-go/compare/v1.75.1...v1.78.0)

### Features

* **api:** updated openapi spec for v1.78.1 ([c9d11ad](https://github.com/dodopayments/dodopayments-go/commit/c9d11ada39bf5723303ecd531dca72820606fb04))

## 1.75.1 (2026-01-29)

Full Changelog: [v1.75.0...v1.75.1](https://github.com/dodopayments/dodopayments-go/compare/v1.75.0...v1.75.1)

### Bug Fixes

* **docs:** fix mcp installation instructions for remote servers ([e3caafc](https://github.com/dodopayments/dodopayments-go/commit/e3caafcd98037abe8ec3236f22c08917fa0abe1b))

## 1.75.0 (2026-01-23)

Full Changelog: [v1.74.0...v1.75.0](https://github.com/dodopayments/dodopayments-go/compare/v1.74.0...v1.75.0)

### Features

* **api:** updated openapi spec to v1.75.0 ([0b8b3e9](https://github.com/dodopayments/dodopayments-go/commit/0b8b3e9c2f6f0ca70b97271c1631e12d70b6c9cd))

## 1.74.0 (2026-01-21)

Full Changelog: [v1.73.0...v1.74.0](https://github.com/dodopayments/dodopayments-go/compare/v1.73.0...v1.74.0)

### Features

* **api:** updated openapi spec to v1.74.0 ([f67d7dd](https://github.com/dodopayments/dodopayments-go/commit/f67d7dd98d750e4513beac4909f5b0517c4e37aa))

## 1.73.0 (2026-01-20)

Full Changelog: [v1.71.1...v1.73.0](https://github.com/dodopayments/dodopayments-go/compare/v1.71.1...v1.73.0)

### Features

* **api:** update openapi spec to v1.73.0 ([355de7c](https://github.com/dodopayments/dodopayments-go/commit/355de7cfa3825067dc6eec5175b583874598ab17))


### Bug Fixes

* **docs:** add missing pointer prefix to api.md return types ([310ba3e](https://github.com/dodopayments/dodopayments-go/commit/310ba3ea1c28143af9fea282e5d56113109165dc))


### Chores

* **internal:** update `actions/checkout` version ([513f313](https://github.com/dodopayments/dodopayments-go/commit/513f313919ad3da3a625b0ce66c94ea6bb37836a))

## 1.71.1 (2026-01-15)

Full Changelog: [v1.71.0...v1.71.1](https://github.com/dodopayments/dodopayments-go/compare/v1.71.0...v1.71.1)

### Chores

* **internal:** codegen related update ([9c19962](https://github.com/dodopayments/dodopayments-go/commit/9c199625083b9c62e5fbb4ebd2c2c9ff7b9c2a5f))
* **internal:** codegen related update ([a89dc99](https://github.com/dodopayments/dodopayments-go/commit/a89dc995a31f27fda83061f7a514ef9ee8a7bf37))

## 1.71.0 (2026-01-07)

Full Changelog: [v1.70.0...v1.71.0](https://github.com/dodopayments/dodopayments-go/compare/v1.70.0...v1.71.0)

### Features

* **api:** updated openapi spec to v1.70.0 ([7280a6c](https://github.com/dodopayments/dodopayments-go/commit/7280a6c16395aa050f2e8a662f04aac2d59eac0c))


### Chores

* **internal:** codegen related update ([31c83ae](https://github.com/dodopayments/dodopayments-go/commit/31c83aeb264f6f793c217f49093371b32cc22f60))


### Documentation

* prominently feature MCP server setup in root SDK readmes ([9409040](https://github.com/dodopayments/dodopayments-go/commit/94090402a509a6cb6ed8162af12b08ab15a4a3d6))

## 1.70.0 (2025-12-23)

Full Changelog: [v1.69.0...v1.70.0](https://github.com/dodopayments/dodopayments-go/compare/v1.69.0...v1.70.0)

### Features

* **api:** manual updates ([c853e71](https://github.com/dodopayments/dodopayments-go/commit/c853e71bd9f3e4933006198c14334c405f0b3414))

## 1.69.0 (2025-12-23)

Full Changelog: [v1.68.0...v1.69.0](https://github.com/dodopayments/dodopayments-go/compare/v1.68.0...v1.69.0)

### Features

* **api:** manual updates ([3596002](https://github.com/dodopayments/dodopayments-go/commit/359600243f2d0f62020dacf86c662e1351aef407))
* **api:** manual updates ([fbd2fa0](https://github.com/dodopayments/dodopayments-go/commit/fbd2fa0bfdd2efff47fc3fec4f49cb97ae637202))
* **api:** manual updates ([704d791](https://github.com/dodopayments/dodopayments-go/commit/704d791904612a3fe0b129d3382dfa7ac630d640))

## 1.68.0 (2025-12-19)

Full Changelog: [v1.67.0...v1.68.0](https://github.com/dodopayments/dodopayments-go/compare/v1.67.0...v1.68.0)

### Features

* **api:** updated openapi spec to v1.68.4 ([8684d29](https://github.com/dodopayments/dodopayments-go/commit/8684d29d7fde35b427ee99c8779f98c34ed37cfd))

## 1.67.0 (2025-12-16)

Full Changelog: [v1.66.2...v1.67.0](https://github.com/dodopayments/dodopayments-go/compare/v1.66.2...v1.67.0)

### Features

* **api:** updated openapi spec to 1.67.0 ([8f7f128](https://github.com/dodopayments/dodopayments-go/commit/8f7f12880d6fc14b93e3e0cfa1ba23439ea4f6ff))

## 1.66.2 (2025-12-12)

Full Changelog: [v1.66.1...v1.66.2](https://github.com/dodopayments/dodopayments-go/compare/v1.66.1...v1.66.2)

### Features

* **api:** manual updates ([6487e42](https://github.com/dodopayments/dodopayments-go/commit/6487e420dacf12360ae6b1f8d5ea6852f2c30ba6))

## 1.66.1 (2025-12-11)

Full Changelog: [v1.66.0...v1.66.1](https://github.com/dodopayments/dodopayments-go/compare/v1.66.0...v1.66.1)

### Chores

* **internal:** codegen related update ([0f35240](https://github.com/dodopayments/dodopayments-go/commit/0f35240e764e7890bc2b4353b62923cace8284e7))

## 1.66.0 (2025-12-08)

Full Changelog: [v1.61.7...v1.66.0](https://github.com/dodopayments/dodopayments-go/compare/v1.61.7...v1.66.0)

### Features

* **api:** updated openapi spec to v1.66.1 ([cbbab55](https://github.com/dodopayments/dodopayments-go/commit/cbbab55cb7f7145461523c86e9941cafab25bd9a))

## 1.61.7 (2025-12-06)

Full Changelog: [v1.61.6...v1.61.7](https://github.com/dodopayments/dodopayments-go/compare/v1.61.6...v1.61.7)

### Bug Fixes

* **mcp:** correct code tool API endpoint ([7c1cb54](https://github.com/dodopayments/dodopayments-go/commit/7c1cb54845f31c7ad41040e96fb086ce9ea538ca))
* rename param to avoid collision ([5fd982e](https://github.com/dodopayments/dodopayments-go/commit/5fd982eab7db61a19a0c32d1c113d08991335435))


### Chores

* elide duplicate aliases ([b2693b7](https://github.com/dodopayments/dodopayments-go/commit/b2693b7d41f56646210953f498a8c3153fb1872f))
* **internal:** codegen related update ([6d76a4b](https://github.com/dodopayments/dodopayments-go/commit/6d76a4b0fbbabf0e97002cef4a6e7a644987b881))

## 1.61.6 (2025-11-19)

Full Changelog: [v1.61.5...v1.61.6](https://github.com/dodopayments/dodopayments-go/compare/v1.61.5...v1.61.6)

### Bug Fixes

* **client:** correctly specify Accept header with */* instead of empty ([4546d72](https://github.com/dodopayments/dodopayments-go/commit/4546d72a1d88c6305acd0ca62471041b4a915a46))

## 1.61.5 (2025-11-17)

Full Changelog: [v1.60.0...v1.61.5](https://github.com/dodopayments/dodopayments-go/compare/v1.60.0...v1.61.5)

### Features

* **api:** updated openapi spec to v1.61.5 ([881523c](https://github.com/dodopayments/dodopayments-go/commit/881523c4d4d0cb8627771967aa7bea4cec94e6a8))

## 1.60.0 (2025-11-14)

Full Changelog: [v1.56.3...v1.60.0](https://github.com/dodopayments/dodopayments-go/compare/v1.56.3...v1.60.0)

### Features

* **api:** added update payment method and updated openapi spec to v1.60.0 ([1f44598](https://github.com/dodopayments/dodopayments-go/commit/1f44598c3b2388553627ab5431477ec430e5f491))

## 1.56.3 (2025-10-29)

Full Changelog: [v1.56.2...v1.56.3](https://github.com/dodopayments/dodopayments-go/compare/v1.56.2...v1.56.3)

### Features

* **api:** updated openapi spec to v1.56.3 ([bc8dbb3](https://github.com/dodopayments/dodopayments-go/commit/bc8dbb3df43c03790813058e22eea68747f6969c))

## 1.56.2 (2025-10-27)

Full Changelog: [v1.56.0...v1.56.2](https://github.com/dodopayments/dodopayments-go/compare/v1.56.0...v1.56.2)

### Features

* **api:** updated to openapi spec v1.56.0 ([ca0416b](https://github.com/dodopayments/dodopayments-go/commit/ca0416b25ff3f72ee22dff87aa3158e1eb8fac70))

## 1.56.0 (2025-10-25)

Full Changelog: [v1.55.7...v1.56.0](https://github.com/dodopayments/dodopayments-go/compare/v1.55.7...v1.56.0)

### Features

* **api:** added unwrap functions for webhooks ([4ac0f36](https://github.com/dodopayments/dodopayments-go/commit/4ac0f36f8b345758728303fc0f37a5512b474aee))

## 1.55.7 (2025-10-17)

Full Changelog: [v1.53.5...v1.55.7](https://github.com/dodopayments/dodopayments-go/compare/v1.53.5...v1.55.7)

### Features

* **api:** updated openapi spec to v1.55.0 ([3e107b3](https://github.com/dodopayments/dodopayments-go/commit/3e107b3d6643da6f73c6b37ef682f75d3deb68f4))
* **api:** updates for openapi spec v1.55.7 ([87308b4](https://github.com/dodopayments/dodopayments-go/commit/87308b489bffc8e88b389946400b58b9d98081f6))

## 1.53.5 (2025-09-26)

Full Changelog: [v1.53.4...v1.53.5](https://github.com/dodopayments/dodopayments-go/compare/v1.53.4...v1.53.5)

### Bug Fixes

* bugfix for setting JSON keys with special characters ([8d7da1c](https://github.com/dodopayments/dodopayments-go/commit/8d7da1cb92986ee60619bedf28aafa2302d6367a))

## 1.53.4 (2025-09-20)

Full Changelog: [v1.53.3...v1.53.4](https://github.com/dodopayments/dodopayments-go/compare/v1.53.3...v1.53.4)

### Bug Fixes

* use slices.Concat instead of sometimes modifying r.Options ([2ebebb3](https://github.com/dodopayments/dodopayments-go/commit/2ebebb3a22b5940f2bacc65c794d9a22452f3a96))


### Chores

* bump minimum go version to 1.22 ([fabab1a](https://github.com/dodopayments/dodopayments-go/commit/fabab1ac6bc85e7b37d956f4d5e4fd72ccf8f2c6))
* do not install brew dependencies in ./scripts/bootstrap by default ([169fb71](https://github.com/dodopayments/dodopayments-go/commit/169fb7155995d659878a1fa28daf6f4b3d9b5caf))
* update more docs for 1.22 ([1b71ec3](https://github.com/dodopayments/dodopayments-go/commit/1b71ec3b661439fa8519be344ca8c01f495a4f0f))

## 1.53.3 (2025-09-13)

Full Changelog: [v1.53.2...v1.53.3](https://github.com/dodopayments/dodopayments-go/compare/v1.53.2...v1.53.3)

### Features

* **api:** added typescript sdk for migration and updated org info ([21b24fa](https://github.com/dodopayments/dodopayments-go/commit/21b24fa5acc71fb8bed1e9d484c393eef17a42e8))

## 1.53.2 (2025-09-13)

Full Changelog: [v1.52.4...v1.53.2](https://github.com/dodopayments/dodopayments-go/compare/v1.52.4...v1.53.2)

### Features

* **api:** updated openapi spec to v1.53.2 with customer credits. ([89fc589](https://github.com/dodopayments/dodopayments-go/commit/89fc589773d6a66fae3d8a55f692a6788aae693e))

## 1.52.4 (2025-09-03)

Full Changelog: [v1.51.0...v1.52.4](https://github.com/dodopayments/dodopayments-go/compare/v1.51.0...v1.52.4)

### Features

* **api:** manual updates ([0cd9aea](https://github.com/dodopayments/dodopayments-go/commit/0cd9aeac621ccea109231f58378fabc325994d6e))
* **api:** updated openapi spec ([d87f3f6](https://github.com/dodopayments/dodopayments-go/commit/d87f3f6352d3f9f2c8944a2f517d19c342ae3c57))
* **api:** updated openapi spec to v1.52.4 ([74b7660](https://github.com/dodopayments/dodopayments-go/commit/74b7660886ffe171ffe1e5bd4d95adf67c2cdb0a))
* updated openapi spec and added model and API functions for Usage Based Billing ([739de63](https://github.com/dodopayments/dodopayments-go/commit/739de632b6dc5dff71b99223cdcd6708534deccd))


### Bug Fixes

* close body before retrying ([9cb7396](https://github.com/dodopayments/dodopayments-go/commit/9cb7396c99f8177b8b7c484479bebcf3d17c180c))

## 1.51.0 (2025-08-22)

Full Changelog: [v1.49.0...v1.51.0](https://github.com/dodopayments/dodopayments-go/compare/v1.49.0...v1.51.0)

### Features

* **api:** updated example ([72473ed](https://github.com/dodopayments/dodopayments-go/commit/72473ed7d4ad1c6639052839c6b3133d923b06d8))
* **api:** updated openapi spec to v1.51.0 and added checkout sessions ([8a1e5e7](https://github.com/dodopayments/dodopayments-go/commit/8a1e5e7b5aef452a49dfc1033d223cb5321ee318))

## 1.49.0 (2025-08-19)

Full Changelog: [v1.48.0...v1.49.0](https://github.com/dodopayments/dodopayments-go/compare/v1.48.0...v1.49.0)

### Features

* **api:** added addons ([093d755](https://github.com/dodopayments/dodopayments-go/commit/093d755aece5219035f418d394fbabdb9299f171))
* **api:** added archive product api ([#31](https://github.com/dodopayments/dodopayments-go/issues/31)) ([b8a1ad3](https://github.com/dodopayments/dodopayments-go/commit/b8a1ad356254b0fd16b4c7e60de7e4e2bbf66310))
* **api:** added brands api in our sdk ([8fd40d9](https://github.com/dodopayments/dodopayments-go/commit/8fd40d97e742829f9dee0c35d4b43f05a87f1821))
* **api:** added change plan api ([b9e8c0f](https://github.com/dodopayments/dodopayments-go/commit/b9e8c0f786769ed95863b48baa498f1ee08e51d8))
* **api:** added discount apis ([#59](https://github.com/dodopayments/dodopayments-go/issues/59)) ([27d2516](https://github.com/dodopayments/dodopayments-go/commit/27d2516073ccc26bfc3c0bb34a86e20cc79bf258))
* **api:** added filter apis ([#25](https://github.com/dodopayments/dodopayments-go/issues/25)) ([6a4478d](https://github.com/dodopayments/dodopayments-go/commit/6a4478d67c115aa5b918ad284c0629f7ae979a59))
* **api:** added invoice api and update openapi spec ([#19](https://github.com/dodopayments/dodopayments-go/issues/19)) ([c8d46f2](https://github.com/dodopayments/dodopayments-go/commit/c8d46f289cc6ba1e444d3bc90914757e739bade3))
* **api:** api update ([#4](https://github.com/dodopayments/dodopayments-go/issues/4)) ([b8d4404](https://github.com/dodopayments/dodopayments-go/commit/b8d4404cab9b4acbcb3b1b198bf169f91c931ffe))
* **api:** fixed api key schema to bearer ([4b3e2c5](https://github.com/dodopayments/dodopayments-go/commit/4b3e2c59747efba73c3d292fbc4e0e9ec1e07181))
* **api:** fixed license key pagination issues in openapi spec ([4e2425b](https://github.com/dodopayments/dodopayments-go/commit/4e2425b88a5d81541c4e07f1defdc3cb9e156f60))
* **api:** fixed openapi spec ([17e87fd](https://github.com/dodopayments/dodopayments-go/commit/17e87fd0a4a018ec6626375ddb6fe2794bf9e32d))
* **api:** fixed openapi spec issues ([#80](https://github.com/dodopayments/dodopayments-go/issues/80)) ([ed4754d](https://github.com/dodopayments/dodopayments-go/commit/ed4754d4ba5c760e44ee08753649eea10abea3b8))
* **api:** manual updates ([a457694](https://github.com/dodopayments/dodopayments-go/commit/a4576947e57b4f6532fa040ecd96e2c8cc49c00d))
* **api:** manual updates ([47c5394](https://github.com/dodopayments/dodopayments-go/commit/47c5394355c16649552e420a4994d440c1cfb92c))
* **api:** manual updates ([19ed8e6](https://github.com/dodopayments/dodopayments-go/commit/19ed8e6daf0e9f9bde67e6358c5df0a76e49f0db))
* **api:** manual updates ([deb9f20](https://github.com/dodopayments/dodopayments-go/commit/deb9f2069aeedea5f37fbeff60a4b3c3ce316903))
* **api:** manual updates ([2c5bd4f](https://github.com/dodopayments/dodopayments-go/commit/2c5bd4fc350b6c6532f18338570ae11b1ed8bd1a))
* **api:** manual updates ([50c3897](https://github.com/dodopayments/dodopayments-go/commit/50c389793375dc0c54119f65696fc5e5b4582f0a))
* **api:** manual updates ([77fc215](https://github.com/dodopayments/dodopayments-go/commit/77fc2154fdddb56eb5dd103946a0f777f2ba623a))
* **api:** manual updates ([d837d02](https://github.com/dodopayments/dodopayments-go/commit/d837d02482099a3f3d7dece77b19dbc751b9ec67))
* **api:** manual updates ([c6c9a1e](https://github.com/dodopayments/dodopayments-go/commit/c6c9a1e65b7ff42eb7c7c407df1831aef274030f))
* **api:** manual updates ([#103](https://github.com/dodopayments/dodopayments-go/issues/103)) ([832bca1](https://github.com/dodopayments/dodopayments-go/commit/832bca1b797bf3df03d5418afc10d66122aea230))
* **api:** manual updates ([#14](https://github.com/dodopayments/dodopayments-go/issues/14)) ([1cbe057](https://github.com/dodopayments/dodopayments-go/commit/1cbe05778e477aa56568645d96685441b1440039))
* **api:** manual updates ([#35](https://github.com/dodopayments/dodopayments-go/issues/35)) ([98c830c](https://github.com/dodopayments/dodopayments-go/commit/98c830c359c2631b6f0b68b8daefc67202bd0d2c))
* **api:** manual updates ([#36](https://github.com/dodopayments/dodopayments-go/issues/36)) ([50d95bd](https://github.com/dodopayments/dodopayments-go/commit/50d95bdb9f1fa6bd4aff30450b8eb7835f6c390b))
* **api:** manual updates ([#40](https://github.com/dodopayments/dodopayments-go/issues/40)) ([f072e49](https://github.com/dodopayments/dodopayments-go/commit/f072e49a36286aa94e7caa0298a6f5ce976178a0))
* **api:** manual updates ([#53](https://github.com/dodopayments/dodopayments-go/issues/53)) ([ec4d194](https://github.com/dodopayments/dodopayments-go/commit/ec4d194791f2c5324d9137ff0c8acb1d45039426))
* **api:** manual updates ([#68](https://github.com/dodopayments/dodopayments-go/issues/68)) ([9e1694b](https://github.com/dodopayments/dodopayments-go/commit/9e1694b6efa6117e4ce1e969266dcce0de75bf93))
* **api:** manual updates ([#88](https://github.com/dodopayments/dodopayments-go/issues/88)) ([40faf2f](https://github.com/dodopayments/dodopayments-go/commit/40faf2f3bd2d7dfd99d0f4b91d80f5f746e6d92b))
* **api:** manual updates ([#95](https://github.com/dodopayments/dodopayments-go/issues/95)) ([a885738](https://github.com/dodopayments/dodopayments-go/commit/a8857389ac409839ccacc78a7ebad1e878cac946))
* **api:** openapi spec changes ([#58](https://github.com/dodopayments/dodopayments-go/issues/58)) ([a8d4793](https://github.com/dodopayments/dodopayments-go/commit/a8d4793ee2a57617c82b0b9052f9a847c1615fcb))
* **api:** openapi spec updated ([#77](https://github.com/dodopayments/dodopayments-go/issues/77)) ([75eb174](https://github.com/dodopayments/dodopayments-go/commit/75eb1742fb57b9abf08ad8370f975a359cb749f7))
* **api:** update via SDK Studio ([3030a4e](https://github.com/dodopayments/dodopayments-go/commit/3030a4eb16daa9093803c344ebde44971dd23dbf))
* **api:** update via SDK Studio ([d55f912](https://github.com/dodopayments/dodopayments-go/commit/d55f9127ee6a387b86ad98b5631504ec53e304dc))
* **api:** update via SDK Studio ([0ee6ea9](https://github.com/dodopayments/dodopayments-go/commit/0ee6ea90cd0bc866b76e2582c105056a06b09d6f))
* **api:** update via SDK Studio ([de430a4](https://github.com/dodopayments/dodopayments-go/commit/de430a447bdb48787f72e54cce9e6cc1b589fa44))
* **api:** update via SDK Studio ([77666d6](https://github.com/dodopayments/dodopayments-go/commit/77666d6e7051e6374b45bfca909ae4104ca84546))
* **api:** update via SDK Studio ([4206df9](https://github.com/dodopayments/dodopayments-go/commit/4206df9eac51b6ec1ccb1537c56db98f092cc899))
* **api:** update via SDK Studio ([26fc816](https://github.com/dodopayments/dodopayments-go/commit/26fc816430d73f0cc361a36d3954e7a782e23690))
* **api:** updated API changes for v0.22.0 ([#49](https://github.com/dodopayments/dodopayments-go/issues/49)) ([d3b999a](https://github.com/dodopayments/dodopayments-go/commit/d3b999aebbb1a062c1f64febb34bff504e99e4e8))
* **api:** updated code for v1.49.0 ([272e1c0](https://github.com/dodopayments/dodopayments-go/commit/272e1c0d25467bd399cf96ca9c30a9e46f520c4c))
* **api:** updated config and updated version to v1.0.0 ([#63](https://github.com/dodopayments/dodopayments-go/issues/63)) ([da24857](https://github.com/dodopayments/dodopayments-go/commit/da24857a1b5091ea8e38b0ee1d6959bb4ef72527))
* **api:** updated open api spec to v1.42.0 ([d2c9973](https://github.com/dodopayments/dodopayments-go/commit/d2c99736491b2d8fee569b97d5b0dde963e3b2c1))
* **api:** updated openapi methods ([#6](https://github.com/dodopayments/dodopayments-go/issues/6)) ([509ecf1](https://github.com/dodopayments/dodopayments-go/commit/509ecf1df441d94731813643c79f0dac5e29e9f4))
* **api:** updated openapi sepc ([#28](https://github.com/dodopayments/dodopayments-go/issues/28)) ([2c0c060](https://github.com/dodopayments/dodopayments-go/commit/2c0c0600f1082c5bb9141b1023457e122cc4acb0))
* **api:** updated openapi spec ([df3395e](https://github.com/dodopayments/dodopayments-go/commit/df3395e217d1f58a08a3696ccd12ca488ea47873))
* **api:** updated openapi spec ([5e34d9b](https://github.com/dodopayments/dodopayments-go/commit/5e34d9bce7ef3715907a22b2854d0cd71d82f3ed))
* **api:** updated openapi spec ([d019788](https://github.com/dodopayments/dodopayments-go/commit/d019788a0e2c0250f6f9a97c460a1b76a923b167))
* **api:** updated openapi spec ([#23](https://github.com/dodopayments/dodopayments-go/issues/23)) ([5cf1c44](https://github.com/dodopayments/dodopayments-go/commit/5cf1c44e0cf618b995297bc02e44d4c70a80824d))
* **api:** updated openapi spec for License Keys ([#11](https://github.com/dodopayments/dodopayments-go/issues/11)) ([f825187](https://github.com/dodopayments/dodopayments-go/commit/f8251877ccf48afe78cc8655d1da2bd032c3515f))
* **api:** updated openapi spec for v1.37.0 ([f9119d9](https://github.com/dodopayments/dodopayments-go/commit/f9119d9303848e072f2c032c31088c63ae90314c))
* **api:** updated openapi spec to 1.27.0 ([a7129ff](https://github.com/dodopayments/dodopayments-go/commit/a7129ffc89fea59b480c22a13c8f93ebc28842b8))
* **api:** updated openapi spec to 1.44.0 ([e4a7915](https://github.com/dodopayments/dodopayments-go/commit/e4a7915bd8b6102804e3fb3763eb8ae5434407f9))
* **api:** updated openapi spec to 1.47.0 ([692e9ce](https://github.com/dodopayments/dodopayments-go/commit/692e9ce2e704820d4b275bf6354d875c0c078576))
* **api:** updated openapi spec to v1.32.0 ([2a91f11](https://github.com/dodopayments/dodopayments-go/commit/2a91f11e58eaf108ce59c0647abf3dfee2d75e50))
* **api:** updated openapi spec to v1.38.0 ([8da4367](https://github.com/dodopayments/dodopayments-go/commit/8da43670e9e0c803408027bdacd93b83f9566ebc))
* **api:** updated openapi spec to v1.40.0 ([0937642](https://github.com/dodopayments/dodopayments-go/commit/0937642c1c49734a8058132c7f3430fde4dcabaf))
* **api:** updated openapi spec to v1.42.5 ([92b9cef](https://github.com/dodopayments/dodopayments-go/commit/92b9cefdd107ba681e33e3b0f67e64e1db213936))
* **api:** updated openapispec to v1.10.1 ([#83](https://github.com/dodopayments/dodopayments-go/issues/83)) ([60e5fbf](https://github.com/dodopayments/dodopayments-go/commit/60e5fbf6906ba46be6d497d4ab0be96930957175))
* **api:** updated readme example ([aac55cf](https://github.com/dodopayments/dodopayments-go/commit/aac55cfaf4eacfcb1f207762eff6b7d65a906013))
* **api:** updated readme example ([a857feb](https://github.com/dodopayments/dodopayments-go/commit/a857feb2f1f08892b0e3d401a435020ab6b8854b))
* **api:** updated stainless config ([#78](https://github.com/dodopayments/dodopayments-go/issues/78)) ([287ad99](https://github.com/dodopayments/dodopayments-go/commit/287ad99c99e093a51e4199a5f064ad6dd275cef1))
* **api:** updated to version 1.34.0 ([6d492b1](https://github.com/dodopayments/dodopayments-go/commit/6d492b166ba75c59a64afc53991b1db967a40fe6))
* **client:** add debug log helper ([d40a334](https://github.com/dodopayments/dodopayments-go/commit/d40a3349fff28e846b268fd9438890ccbe90bed1))
* **client:** add support for endpoint-specific base URLs in python ([29fe06d](https://github.com/dodopayments/dodopayments-go/commit/29fe06d4fb5781ab013fbb7a42d5ff6c27f3779a))
* **client:** add support for reading base URL from environment variable ([bebe577](https://github.com/dodopayments/dodopayments-go/commit/bebe5779bd8a75635b3254e1fd7e2e3815884f16))
* **client:** allow custom baseurls without trailing slash ([#70](https://github.com/dodopayments/dodopayments-go/issues/70)) ([77ce37c](https://github.com/dodopayments/dodopayments-go/commit/77ce37cf301d398c60e90760948cdadc70505403))
* **client:** improve default client options support ([#74](https://github.com/dodopayments/dodopayments-go/issues/74)) ([2138240](https://github.com/dodopayments/dodopayments-go/commit/21382404f884d3b7c2aee89e9eec75f78d44aeba))
* **client:** send `X-Stainless-Timeout` header ([#46](https://github.com/dodopayments/dodopayments-go/issues/46)) ([bb7da3e](https://github.com/dodopayments/dodopayments-go/commit/bb7da3ed9cf101ef18cc91fb40a38ffcecd520f3))
* **client:** support custom http clients ([#101](https://github.com/dodopayments/dodopayments-go/issues/101)) ([d617da4](https://github.com/dodopayments/dodopayments-go/commit/d617da4889bdb246e187038c52af2cc2d9c76181))
* **client:** support optional json html escaping ([3ba8a77](https://github.com/dodopayments/dodopayments-go/commit/3ba8a773627f03ac92efa314ebc47dfcc7b36e5f))


### Bug Fixes

* **client:** clean up reader resources ([73fb3f1](https://github.com/dodopayments/dodopayments-go/commit/73fb3f1d112c7c181178f3496006dd7f178b58f6))
* **client:** correctly update body in WithJSONSet ([1c4550b](https://github.com/dodopayments/dodopayments-go/commit/1c4550b027649d656f35896c2378f9215474cadb))
* **client:** don't truncate manually specified filenames ([#57](https://github.com/dodopayments/dodopayments-go/issues/57)) ([cfde088](https://github.com/dodopayments/dodopayments-go/commit/cfde088614a9bba1cab49788930185e04c7a5487))
* **client:** process custom base url ahead of time ([fb394ff](https://github.com/dodopayments/dodopayments-go/commit/fb394ff29ca5ee6b84e7313059f6ff34534ffcce))
* **client:** return error on bad custom url instead of panic ([#99](https://github.com/dodopayments/dodopayments-go/issues/99)) ([f89f12c](https://github.com/dodopayments/dodopayments-go/commit/f89f12c221accb0a1c70c7a5cd05809a20d0bdbf))
* do not call path.Base on ContentType ([#55](https://github.com/dodopayments/dodopayments-go/issues/55)) ([46275f9](https://github.com/dodopayments/dodopayments-go/commit/46275f99fdb12acf93c87fef40da2d75731de85b))
* don't try to deserialize as json when ResponseBodyInto is []byte ([1f128b1](https://github.com/dodopayments/dodopayments-go/commit/1f128b1e87bb23f65d96a9aaf0e2929a0ec7ac6b))
* fix apijson.Port for embedded structs ([#33](https://github.com/dodopayments/dodopayments-go/issues/33)) ([0cfaa51](https://github.com/dodopayments/dodopayments-go/commit/0cfaa51eaf52d513626fef0e87575417f590f96c))
* fix apijson.Port for embedded structs ([#34](https://github.com/dodopayments/dodopayments-go/issues/34)) ([e6e34a5](https://github.com/dodopayments/dodopayments-go/commit/e6e34a557c9883c72c985a803643e7741e3d1ae2))
* fix early cancel when RequestTimeout is provided for streaming requests ([#51](https://github.com/dodopayments/dodopayments-go/issues/51)) ([3b74daa](https://github.com/dodopayments/dodopayments-go/commit/3b74daa5b6004739ed46d06a22c0c848fc15dffd))
* fix unicode encoding for json ([#42](https://github.com/dodopayments/dodopayments-go/issues/42)) ([30a9148](https://github.com/dodopayments/dodopayments-go/commit/30a9148c58619de43e688795ff4769fb94c1ff94))
* handle empty bodies in WithJSONSet ([b64531d](https://github.com/dodopayments/dodopayments-go/commit/b64531d669147a2348e0d75c8aed869f519d9ef6))
* **pagination:** check if page data is empty in GetNextPage ([45cb300](https://github.com/dodopayments/dodopayments-go/commit/45cb30065c8e0fe92ebdc056cbf2f82c7a6c2bf6))
* **test:** return early after test failure ([#92](https://github.com/dodopayments/dodopayments-go/issues/92)) ([54657bf](https://github.com/dodopayments/dodopayments-go/commit/54657bf4605d4cca984f4d4741ea40c0f67f3cb2))


### Chores

* add request options to client tests ([#90](https://github.com/dodopayments/dodopayments-go/issues/90)) ([aef7f12](https://github.com/dodopayments/dodopayments-go/commit/aef7f129bd041ef4a98043bee3e62032fa38d4dd))
* add UnionUnmarshaler for responses that are interfaces ([#48](https://github.com/dodopayments/dodopayments-go/issues/48)) ([3e27164](https://github.com/dodopayments/dodopayments-go/commit/3e271646490c6b5be180315e49018d32b4c06798))
* **ci:** add timeout thresholds for CI jobs ([a9fcd3a](https://github.com/dodopayments/dodopayments-go/commit/a9fcd3a222b95aec8ef81a4b03c341299421ba51))
* **ci:** enable for pull requests ([76a6efa](https://github.com/dodopayments/dodopayments-go/commit/76a6efa4f48ea67d9b2a3dc7118ea6d2a3c8ca71))
* **ci:** only run for pushes and fork pull requests ([9412686](https://github.com/dodopayments/dodopayments-go/commit/941268665a73e5dcfaf58ab314b54e5f4997aa2a))
* **ci:** only use depot for staging repos ([5023864](https://github.com/dodopayments/dodopayments-go/commit/5023864eb583ff9546350a81fc346a028d7cbc68))
* configure new SDK language ([5838775](https://github.com/dodopayments/dodopayments-go/commit/5838775e08ee84ffd6ee51ff49fb2b41403a48e8))
* configure new SDK language ([3234950](https://github.com/dodopayments/dodopayments-go/commit/3234950c15a41f39374cc21dd797ce5ca36b9465))
* **docs:** document pre-request options ([e6bc2bb](https://github.com/dodopayments/dodopayments-go/commit/e6bc2bbc410fd872d38883373c5c42d0cf66185d))
* **docs:** grammar improvements ([7bdddc5](https://github.com/dodopayments/dodopayments-go/commit/7bdddc5e42d919dc8dd3955ad853c682213d180c))
* **docs:** improve security documentation ([#86](https://github.com/dodopayments/dodopayments-go/issues/86)) ([6434101](https://github.com/dodopayments/dodopayments-go/commit/643410177754b0038506724bb99e978b8f183558))
* fix typos ([#93](https://github.com/dodopayments/dodopayments-go/issues/93)) ([24e3794](https://github.com/dodopayments/dodopayments-go/commit/24e3794e902ced8f1ce4d5c44bd6553418e6228a))
* go live ([#1](https://github.com/dodopayments/dodopayments-go/issues/1)) ([3f0a126](https://github.com/dodopayments/dodopayments-go/commit/3f0a1260f79359f3d81bc01787b157fefa5401f6))
* improve devcontainer setup ([ab0efc2](https://github.com/dodopayments/dodopayments-go/commit/ab0efc2ccb62eb8f0f9b7f7b3664f943c3e8fb4b))
* **internal:** codegen related update ([09cf967](https://github.com/dodopayments/dodopayments-go/commit/09cf9670902b90e4d5656c862d3cd11c75660c5e))
* **internal:** codegen related update ([03120e4](https://github.com/dodopayments/dodopayments-go/commit/03120e40e20de92e633282e6d18e691b3e252dd2))
* **internal:** codegen related update ([#17](https://github.com/dodopayments/dodopayments-go/issues/17)) ([ed23cf5](https://github.com/dodopayments/dodopayments-go/commit/ed23cf58b49294b0d541652a329a82f9ba972315))
* **internal:** codegen related update ([#21](https://github.com/dodopayments/dodopayments-go/issues/21)) ([a1ab8df](https://github.com/dodopayments/dodopayments-go/commit/a1ab8dfc177785282ad8924f1ce1badb894d2ee4))
* **internal:** codegen related update ([#61](https://github.com/dodopayments/dodopayments-go/issues/61)) ([8787db0](https://github.com/dodopayments/dodopayments-go/commit/8787db0d88bff758825f9cd212c9ed9a4d2453d0))
* **internal:** codegen related update ([#72](https://github.com/dodopayments/dodopayments-go/issues/72)) ([30037ad](https://github.com/dodopayments/dodopayments-go/commit/30037ad1ea3c840fee3b3ae0abd600e685a6c146))
* **internal:** codegen related update ([#8](https://github.com/dodopayments/dodopayments-go/issues/8)) ([e740094](https://github.com/dodopayments/dodopayments-go/commit/e74009426f6606f90863bfaa8e082d65dde1e533))
* **internal:** expand CI branch coverage ([f0fd36c](https://github.com/dodopayments/dodopayments-go/commit/f0fd36c367f7384e09331bf4d10788e615bb77cb))
* **internal:** fix lint script for tests ([f94d2a6](https://github.com/dodopayments/dodopayments-go/commit/f94d2a62b43fa7abd5f8344b2f4e3c1a83d9271e))
* **internal:** reduce CI branch coverage ([3962b87](https://github.com/dodopayments/dodopayments-go/commit/3962b8708a4c12ffcf7ed15fcd611f6beab386e3))
* **internal:** remove extra empty newlines ([#76](https://github.com/dodopayments/dodopayments-go/issues/76)) ([7acf0e0](https://github.com/dodopayments/dodopayments-go/commit/7acf0e0ec637954c0b947a7b4b3b71505190b355))
* **internal:** update comment in script ([c5217c1](https://github.com/dodopayments/dodopayments-go/commit/c5217c1d9fa08988310645b43ec10b2f5579448d))
* lint tests ([5e274f3](https://github.com/dodopayments/dodopayments-go/commit/5e274f34a931312dca5d11ab6f57bc956236035f))
* lint tests in subpackages ([f67936f](https://github.com/dodopayments/dodopayments-go/commit/f67936ffa1c800a60a6d885a66aa85a1f4f1cce0))
* make go mod tidy continue on error ([1830def](https://github.com/dodopayments/dodopayments-go/commit/1830defd71e8a58822ca5a1b71507ff4183b6d7a))
* refactor client tests ([#38](https://github.com/dodopayments/dodopayments-go/issues/38)) ([0cb5d5f](https://github.com/dodopayments/dodopayments-go/commit/0cb5d5f63589bf7d95458178e58ecfa6fefb6a04))
* update @stainless-api/prism-cli to v5.15.0 ([d92cb26](https://github.com/dodopayments/dodopayments-go/commit/d92cb2628c12a7d2d0fde615179bdf3b081a792f))
* use strconv.ParseInt instead of strconv.Atoi for pagination params ([#67](https://github.com/dodopayments/dodopayments-go/issues/67)) ([975409c](https://github.com/dodopayments/dodopayments-go/commit/975409c57f468a44a0a916e721ded6a9b56f19c3))


### Documentation

* document raw responses ([#44](https://github.com/dodopayments/dodopayments-go/issues/44)) ([e0867f7](https://github.com/dodopayments/dodopayments-go/commit/e0867f783275ed13bcfc16faa7ac437c618e1044))
* update documentation links to be more uniform ([8ac3393](https://github.com/dodopayments/dodopayments-go/commit/8ac3393428ec7e4978848188641f492fadd80de3))
* update URLs from stainlessapi.com to stainless.com ([#65](https://github.com/dodopayments/dodopayments-go/issues/65)) ([bd9582e](https://github.com/dodopayments/dodopayments-go/commit/bd9582e436e69fc8b3253bff91bbf35d416dcdfc))

## 1.48.0 (2025-08-13)

Full Changelog: [v1.47.0...v1.48.0](https://github.com/dodopayments/dodopayments-go/compare/v1.47.0...v1.48.0)

### Features

* **api:** manual updates ([dc66646](https://github.com/dodopayments/dodopayments-go/commit/dc66646d4a3b99dc7cb3dbb6b8f1e11bb4787e18))
* **api:** manual updates ([5e35816](https://github.com/dodopayments/dodopayments-go/commit/5e358167ac7408455b0f1dc1d1a01f99338fc4a5))
* **api:** updated code for v1.49.0 ([b16ce4b](https://github.com/dodopayments/dodopayments-go/commit/b16ce4b3896a53991fa9728fb38f0680f2d04ead))

## 1.47.0 (2025-08-11)

Full Changelog: [v1.44.0...v1.47.0](https://github.com/dodopayments/dodopayments-go/compare/v1.44.0...v1.47.0)

### Features

* **api:** updated openapi spec to 1.47.0 ([12ee7f6](https://github.com/dodopayments/dodopayments-go/commit/12ee7f65a6f77aecffdee094bcdcf24e297af951))
* **client:** support optional json html escaping ([2182455](https://github.com/dodopayments/dodopayments-go/commit/21824553f576e67f44e1f98947d9ff0bbd6efd90))


### Chores

* **internal:** update comment in script ([c3c920a](https://github.com/dodopayments/dodopayments-go/commit/c3c920afede3ea3be6e62f3410d7f0501ff77df8))
* update @stainless-api/prism-cli to v5.15.0 ([c9b7e3b](https://github.com/dodopayments/dodopayments-go/commit/c9b7e3bf00a976e61158e2e171792832f13de684))

## 1.44.0 (2025-08-02)

Full Changelog: [v1.43.0...v1.44.0](https://github.com/dodopayments/dodopayments-go/compare/v1.43.0...v1.44.0)

### Features

* **api:** updated openapi spec to 1.44.0 ([21c42a2](https://github.com/dodopayments/dodopayments-go/commit/21c42a2f35564c8fd46168c16acdc1d66f06bfaf))

## 1.43.0 (2025-07-23)

Full Changelog: [v1.42.0...v1.43.0](https://github.com/dodopayments/dodopayments-go/compare/v1.42.0...v1.43.0)

### Features

* **api:** updated openapi spec to v1.42.5 ([e33c704](https://github.com/dodopayments/dodopayments-go/commit/e33c70413b53e72cca142e803047d4e60720f887))


### Bug Fixes

* **client:** process custom base url ahead of time ([cc689bd](https://github.com/dodopayments/dodopayments-go/commit/cc689bd158d796c55f83e75d1a427c274ec8120a))

## 1.42.0 (2025-07-16)

Full Changelog: [v1.39.0...v1.42.0](https://github.com/dodopayments/dodopayments-go/compare/v1.39.0...v1.42.0)

### Features

* **api:** updated open api spec to v1.42.0 ([454e5a0](https://github.com/dodopayments/dodopayments-go/commit/454e5a03741b6d859b3105998cac6237384b6f5a))

## 1.39.0 (2025-07-15)

Full Changelog: [v1.38.2...v1.39.0](https://github.com/dodopayments/dodopayments-go/compare/v1.38.2...v1.39.0)

### Features

* **api:** updated openapi spec to v1.40.0 ([8d9cfd8](https://github.com/dodopayments/dodopayments-go/commit/8d9cfd8f3fa7f99b152ac0fc94af525acc323216))


### Chores

* lint tests in subpackages ([ffdb5a4](https://github.com/dodopayments/dodopayments-go/commit/ffdb5a4bdcd9dc8199b7503879f1ed9e862448f8))

## 1.38.2 (2025-07-09)

Full Changelog: [v1.38.1...v1.38.2](https://github.com/dodopayments/dodopayments-go/compare/v1.38.1...v1.38.2)

### Chores

* **internal:** fix lint script for tests ([98d7e1f](https://github.com/dodopayments/dodopayments-go/commit/98d7e1fd4c8fe3cf3e41f78edb4f0bd2a614b4b8))

## 1.38.1 (2025-07-08)

Full Changelog: [v1.38.0...v1.38.1](https://github.com/dodopayments/dodopayments-go/compare/v1.38.0...v1.38.1)

### Chores

* lint tests ([ac4e9e6](https://github.com/dodopayments/dodopayments-go/commit/ac4e9e6f28533ac38b5d22b203ee4dcd423754da))

## 1.38.0 (2025-07-05)

Full Changelog: [v1.37.0...v1.38.0](https://github.com/dodopayments/dodopayments-go/compare/v1.37.0...v1.38.0)

### Features

* **api:** updated openapi spec to v1.38.0 ([dcedc65](https://github.com/dodopayments/dodopayments-go/commit/dcedc65bb2746175c0cd0b2497e0d8c08def8abc))

## 1.37.0 (2025-07-02)

Full Changelog: [v1.34.1...v1.37.0](https://github.com/dodopayments/dodopayments-go/compare/v1.34.1...v1.37.0)

### Features

* **api:** updated openapi spec for v1.37.0 ([d30877b](https://github.com/dodopayments/dodopayments-go/commit/d30877b15a9b2afbebec951cdf6a3d180dd92de8))


### Bug Fixes

* don't try to deserialize as json when ResponseBodyInto is []byte ([93f4181](https://github.com/dodopayments/dodopayments-go/commit/93f41811368755de1b155f350e9b318ff2e1455f))
* **pagination:** check if page data is empty in GetNextPage ([75db278](https://github.com/dodopayments/dodopayments-go/commit/75db2787fcf1a25fafb2179c6c02180bf2e2723e))


### Chores

* **ci:** only run for pushes and fork pull requests ([523798a](https://github.com/dodopayments/dodopayments-go/commit/523798a2af676b41e6abf1e63596e6b88d4cca8b))

## 1.34.1 (2025-06-21)

Full Changelog: [v1.34.0...v1.34.1](https://github.com/dodopayments/dodopayments-go/compare/v1.34.0...v1.34.1)

## 1.34.0 (2025-06-18)

Full Changelog: [v1.32.0...v1.34.0](https://github.com/dodopayments/dodopayments-go/compare/v1.32.0...v1.34.0)

### Features

* **api:** updated to version 1.34.0 ([5d11342](https://github.com/dodopayments/dodopayments-go/commit/5d11342e2f69e292141166f5ce8ca0ac592c2826))
* **client:** add debug log helper ([3dc8c47](https://github.com/dodopayments/dodopayments-go/commit/3dc8c47637fb9f0940375b4764fbffdd4557a087))


### Chores

* **ci:** enable for pull requests ([99a67e6](https://github.com/dodopayments/dodopayments-go/commit/99a67e6a049b9bade204c9043d0bf03430b8835f))

## 1.32.0 (2025-06-09)

Full Changelog: [v1.30.2...v1.32.0](https://github.com/dodopayments/dodopayments-go/compare/v1.30.2...v1.32.0)

### Features

* **api:** updated openapi spec to v1.32.0 ([b8a42ad](https://github.com/dodopayments/dodopayments-go/commit/b8a42add4a7b4762f7f6719ae93a34c1bbb240ea))

## 1.30.2 (2025-06-04)

Full Changelog: [v1.30.0...v1.30.2](https://github.com/dodopayments/dodopayments-go/compare/v1.30.0...v1.30.2)

### Features

* **api:** fixed openapi spec ([c16ab44](https://github.com/dodopayments/dodopayments-go/commit/c16ab442b86129bc70f65ce331a0b87a261a5bcb))

## 1.30.0 (2025-06-02)

Full Changelog: [v1.27.0...v1.30.0](https://github.com/dodopayments/dodopayments-go/compare/v1.27.0...v1.30.0)

### Features

* **api:** manual updates ([cd3ac15](https://github.com/dodopayments/dodopayments-go/commit/cd3ac15f6f4fd293580224f076c989515402bfbe))


### Chores

* make go mod tidy continue on error ([377ec0c](https://github.com/dodopayments/dodopayments-go/commit/377ec0cff8b734bd626a36f7c37e9b6ede76978f))

## 1.27.0 (2025-05-26)

Full Changelog: [v1.25.0...v1.27.0](https://github.com/dodopayments/dodopayments-go/compare/v1.25.0...v1.27.0)

### Features

* **api:** added brands api in our sdk ([b35aa67](https://github.com/dodopayments/dodopayments-go/commit/b35aa6765326ebfd27c881e59f2d7e77c79fbccb))
* **api:** updated openapi spec to 1.27.0 ([62964db](https://github.com/dodopayments/dodopayments-go/commit/62964db3918c3f764ea9c9a1b176c1f715ef8bbd))


### Chores

* **docs:** grammar improvements ([e9a332c](https://github.com/dodopayments/dodopayments-go/commit/e9a332c0e20d69d0c3b93330188bb9a4ab68bc2e))
* improve devcontainer setup ([112f5c2](https://github.com/dodopayments/dodopayments-go/commit/112f5c2bcb1913e34457968f2028004583399b41))

## 1.25.0 (2025-05-17)

Full Changelog: [v1.22.0...v1.25.0](https://github.com/dodopayments/dodopayments-go/compare/v1.22.0...v1.25.0)

### Features

* **api:** updated openapi spec ([eefc5f8](https://github.com/dodopayments/dodopayments-go/commit/eefc5f8f4427820a399177f55554d3e787ae635b))
* **client:** add support for endpoint-specific base URLs in python ([b27eaa8](https://github.com/dodopayments/dodopayments-go/commit/b27eaa81cec506e81092b6e70e5510759ea59f29))

## 1.22.0 (2025-05-09)

Full Changelog: [v1.20.0...v1.22.0](https://github.com/dodopayments/dodopayments-go/compare/v1.20.0...v1.22.0)

### Features

* **api:** fixed api key schema to bearer ([8f68c28](https://github.com/dodopayments/dodopayments-go/commit/8f68c288629378a35ee4cc37ab1a001ed47ca3bb))
* **api:** manual updates ([49fc0bc](https://github.com/dodopayments/dodopayments-go/commit/49fc0bcbd8baea3bf23e586e18b48c524e4eda1e))
* **api:** updated openapi spec ([7a5f7e9](https://github.com/dodopayments/dodopayments-go/commit/7a5f7e96e1fc121b811992b4a72787c1bc6237e0))


### Bug Fixes

* **client:** clean up reader resources ([18f1eb1](https://github.com/dodopayments/dodopayments-go/commit/18f1eb1cc94554185add08b6512953d0f3b71ced))
* **client:** correctly update body in WithJSONSet ([0791e69](https://github.com/dodopayments/dodopayments-go/commit/0791e69f6a3e4cfde4fa5e01319ec284bb405cdd))


### Chores

* **internal:** codegen related update ([7631a6e](https://github.com/dodopayments/dodopayments-go/commit/7631a6e94f8f4f91318215afbfacbb3e6c6740e3))

## 1.20.0 (2025-05-01)

Full Changelog: [v1.19.0...v1.20.0](https://github.com/dodopayments/dodopayments-go/compare/v1.19.0...v1.20.0)

### Features

* **api:** added addons ([e62c54a](https://github.com/dodopayments/dodopayments-go/commit/e62c54a3049f4e530c8bf7d31399bbcd4358069c))
* **api:** updated readme example ([17f7321](https://github.com/dodopayments/dodopayments-go/commit/17f732157a5968a1935a04368231611267e2ccd8))
* **api:** updated readme example ([0885db4](https://github.com/dodopayments/dodopayments-go/commit/0885db4292cc78543f30a3211acab035b4c96f28))

## 1.19.0 (2025-04-30)

Full Changelog: [v1.18.3...v1.19.0](https://github.com/dodopayments/dodopayments-go/compare/v1.18.3...v1.19.0)

### Features

* **api:** manual updates ([b39feb5](https://github.com/dodopayments/dodopayments-go/commit/b39feb55d041614f075715455434d3a3ad58680c))


### Bug Fixes

* handle empty bodies in WithJSONSet ([c4a512f](https://github.com/dodopayments/dodopayments-go/commit/c4a512f5e226afea4b2fb511e248e200be09f6cc))

## 1.18.3 (2025-04-25)

Full Changelog: [v1.18.1...v1.18.3](https://github.com/dodopayments/dodopayments-go/compare/v1.18.1...v1.18.3)

### Features

* **api:** manual updates ([ed657d9](https://github.com/dodopayments/dodopayments-go/commit/ed657d96f645508274c822d09c5ff9b920a53963))

## 1.18.1 (2025-04-24)

Full Changelog: [v1.18.0...v1.18.1](https://github.com/dodopayments/dodopayments-go/compare/v1.18.0...v1.18.1)

### Chores

* **ci:** only use depot for staging repos ([675733f](https://github.com/dodopayments/dodopayments-go/commit/675733f2a217e9f2cb6c11e5c5b02f579e176f17))
* **internal:** codegen related update ([13d98e5](https://github.com/dodopayments/dodopayments-go/commit/13d98e58ae49b29df988eec666dcd932225afc48))

## 1.18.0 (2025-04-23)

Full Changelog: [v1.17.0...v1.18.0](https://github.com/dodopayments/dodopayments-go/compare/v1.17.0...v1.18.0)

### Features

* **api:** added change plan api ([680c698](https://github.com/dodopayments/dodopayments-go/commit/680c698c4e5a2bf90fdb74e953ac548667916ae2))
* **api:** manual updates ([ff481c9](https://github.com/dodopayments/dodopayments-go/commit/ff481c94c1bcfc6dbd48de598bcd84ce26f57149))


### Chores

* **ci:** add timeout thresholds for CI jobs ([65dace7](https://github.com/dodopayments/dodopayments-go/commit/65dace711d0670213088c9ac0aeaa4ba545eaa92))

## 1.17.0 (2025-04-22)

Full Changelog: [v1.16.1...v1.17.0](https://github.com/dodopayments/dodopayments-go/compare/v1.16.1...v1.17.0)

### Features

* **api:** manual updates ([c50a143](https://github.com/dodopayments/dodopayments-go/commit/c50a143039d8aaf12250313a9e114194b3194238))

## 1.16.1 (2025-04-18)

Full Changelog: [v1.14.2...v1.16.1](https://github.com/dodopayments/dodopayments-go/compare/v1.14.2...v1.16.1)

### Features

* **api:** manual updates ([a8c1288](https://github.com/dodopayments/dodopayments-go/commit/a8c12886836a34a7203eff023151beb20e8fb5fb))

## 1.14.2 (2025-04-17)

Full Changelog: [v1.14.1...v1.14.2](https://github.com/dodopayments/dodopayments-go/compare/v1.14.1...v1.14.2)

### Chores

* configure new SDK language ([9f96b13](https://github.com/dodopayments/dodopayments-go/commit/9f96b1376a5dec7bf065e9cfd3dfd4634ec9f6ac))

## 1.14.1 (2025-04-17)

Full Changelog: [v1.14.0...v1.14.1](https://github.com/dodopayments/dodopayments-go/compare/v1.14.0...v1.14.1)

### Features

* **client:** add support for reading base URL from environment variable ([6657397](https://github.com/dodopayments/dodopayments-go/commit/665739756fa0ded950f8626a0457f133d257afeb))


### Chores

* **docs:** document pre-request options ([c9e2855](https://github.com/dodopayments/dodopayments-go/commit/c9e285561788daeb2e473f6a9bafa4560b87a335))


### Documentation

* update documentation links to be more uniform ([deb7632](https://github.com/dodopayments/dodopayments-go/commit/deb763245f79c62e1cd0db30c6a2ce7f0d65d14a))

## 1.14.0 (2025-04-11)

Full Changelog: [v1.13.0...v1.14.0](https://github.com/dodopayments/dodopayments-go/compare/v1.13.0...v1.14.0)

### Features

* **api:** fixed license key pagination issues in openapi spec ([7a94e11](https://github.com/dodopayments/dodopayments-go/commit/7a94e11b04f3f0ada8518df06b9227216cde6e89))
* **api:** updated openapi spec ([79ea42b](https://github.com/dodopayments/dodopayments-go/commit/79ea42bdcc769eacf61e6013ee3cf213ba19a9d5))


### Chores

* **internal:** expand CI branch coverage ([0fa813a](https://github.com/dodopayments/dodopayments-go/commit/0fa813a6008d1c566d63416261f7ef7572eb302b))
* **internal:** reduce CI branch coverage ([70875a9](https://github.com/dodopayments/dodopayments-go/commit/70875a9c4054caa61eac8bbc6fe871c2e658a6db))

## 1.13.0 (2025-04-08)

Full Changelog: [v1.11.1...v1.13.0](https://github.com/dodopayments/dodopayments-go/compare/v1.11.1...v1.13.0)

### Features

* **api:** manual updates ([#103](https://github.com/dodopayments/dodopayments-go/issues/103)) ([0dc45f8](https://github.com/dodopayments/dodopayments-go/commit/0dc45f872e78b01f6349636b772f48cff3607bb1))
* **client:** support custom http clients ([#101](https://github.com/dodopayments/dodopayments-go/issues/101)) ([1eb6207](https://github.com/dodopayments/dodopayments-go/commit/1eb6207facbfa22c85d4a492a72cdf8cf4eac9d1))

## 1.11.1 (2025-04-05)

Full Changelog: [v1.11.0...v1.11.1](https://github.com/dodopayments/dodopayments-go/compare/v1.11.0...v1.11.1)

### Bug Fixes

* **client:** return error on bad custom url instead of panic ([#99](https://github.com/dodopayments/dodopayments-go/issues/99)) ([ed014bd](https://github.com/dodopayments/dodopayments-go/commit/ed014bdef82cb23fe4d1bb3269efe9732f883a0f))

## 1.11.0 (2025-03-28)

Full Changelog: [v1.10.4...v1.11.0](https://github.com/dodopayments/dodopayments-go/compare/v1.10.4...v1.11.0)

### Features

* **api:** manual updates ([#95](https://github.com/dodopayments/dodopayments-go/issues/95)) ([10fd546](https://github.com/dodopayments/dodopayments-go/commit/10fd546f1ad499ceab8fe56fb5dbcba01599a99f))

## 1.10.4 (2025-03-28)

Full Changelog: [v1.10.3...v1.10.4](https://github.com/dodopayments/dodopayments-go/compare/v1.10.3...v1.10.4)

### Bug Fixes

* **test:** return early after test failure ([#92](https://github.com/dodopayments/dodopayments-go/issues/92)) ([34fbb82](https://github.com/dodopayments/dodopayments-go/commit/34fbb82a253dc8929cdcd7ea55df5e27c9cd85b4))


### Chores

* add request options to client tests ([#90](https://github.com/dodopayments/dodopayments-go/issues/90)) ([c40f8e9](https://github.com/dodopayments/dodopayments-go/commit/c40f8e94da595050a56f3bfa74c432b69d53e672))
* fix typos ([#93](https://github.com/dodopayments/dodopayments-go/issues/93)) ([8f9e245](https://github.com/dodopayments/dodopayments-go/commit/8f9e245dc32500d6c25a11f423b8f7f5902c49c3))

## 1.10.3 (2025-03-25)

Full Changelog: [v1.10.1...v1.10.3](https://github.com/dodopayments/dodopayments-go/compare/v1.10.1...v1.10.3)

### Features

* **api:** manual updates ([#88](https://github.com/dodopayments/dodopayments-go/issues/88)) ([453a530](https://github.com/dodopayments/dodopayments-go/commit/453a53076a88d87f1322f261b801fb2a25676846))


### Chores

* **docs:** improve security documentation ([#86](https://github.com/dodopayments/dodopayments-go/issues/86)) ([29c6a85](https://github.com/dodopayments/dodopayments-go/commit/29c6a85f04866ba20bfdfecd0497387763aacc41))

## 1.10.1 (2025-03-21)

Full Changelog: [v1.7.0...v1.10.1](https://github.com/dodopayments/dodopayments-go/compare/v1.7.0...v1.10.1)

### Features

* **api:** updated openapispec to v1.10.1 ([#83](https://github.com/dodopayments/dodopayments-go/issues/83)) ([f396b68](https://github.com/dodopayments/dodopayments-go/commit/f396b6817031dfabb57865a3f8883a5456ea17d3))

## 1.7.0 (2025-03-14)

Full Changelog: [v1.6.3...v1.7.0](https://github.com/dodopayments/dodopayments-go/compare/v1.6.3...v1.7.0)

### Features

* **api:** fixed openapi spec issues ([#80](https://github.com/dodopayments/dodopayments-go/issues/80)) ([69727b9](https://github.com/dodopayments/dodopayments-go/commit/69727b9950f8953200070c6f9379c6e5007042c8))

## 1.6.3 (2025-03-14)

Full Changelog: [v1.5.1...v1.6.3](https://github.com/dodopayments/dodopayments-go/compare/v1.5.1...v1.6.3)

### Features

* **api:** openapi spec updated ([#77](https://github.com/dodopayments/dodopayments-go/issues/77)) ([45cc3ba](https://github.com/dodopayments/dodopayments-go/commit/45cc3baa9617699d0a5dec55eb2fa1ce48cbd676))
* **api:** updated stainless config ([#78](https://github.com/dodopayments/dodopayments-go/issues/78)) ([5b42536](https://github.com/dodopayments/dodopayments-go/commit/5b425369e01693925e5e7ae76625de401a2a80b3))
* **client:** improve default client options support ([#74](https://github.com/dodopayments/dodopayments-go/issues/74)) ([e965c60](https://github.com/dodopayments/dodopayments-go/commit/e965c6044741a43205028d2968311ce9eac8c72e))


### Chores

* **internal:** remove extra empty newlines ([#76](https://github.com/dodopayments/dodopayments-go/issues/76)) ([7597ba9](https://github.com/dodopayments/dodopayments-go/commit/7597ba94050f9b237b72a4580c22f4fe290c7185))

## 1.5.1 (2025-03-12)

Full Changelog: [v1.5.0...v1.5.1](https://github.com/dodopayments/dodopayments-go/compare/v1.5.0...v1.5.1)

### Features

* **client:** allow custom baseurls without trailing slash ([#70](https://github.com/dodopayments/dodopayments-go/issues/70)) ([26e932f](https://github.com/dodopayments/dodopayments-go/commit/26e932f83d6ded011e04e51dbcd5681c8cf367ce))


### Chores

* **internal:** codegen related update ([#72](https://github.com/dodopayments/dodopayments-go/issues/72)) ([ebd029c](https://github.com/dodopayments/dodopayments-go/commit/ebd029ce62659312c4ea66ee67f7124ff3cd2e7d))

## 1.5.0 (2025-03-07)

Full Changelog: [v1.0.0...v1.5.0](https://github.com/dodopayments/dodopayments-go/compare/v1.0.0...v1.5.0)

### Features

* **api:** manual updates ([#68](https://github.com/dodopayments/dodopayments-go/issues/68)) ([5966b33](https://github.com/dodopayments/dodopayments-go/commit/5966b33933679146bebefe17c0150993f7fe2f08))


### Chores

* use strconv.ParseInt instead of strconv.Atoi for pagination params ([#67](https://github.com/dodopayments/dodopayments-go/issues/67)) ([c69b09d](https://github.com/dodopayments/dodopayments-go/commit/c69b09d3022e892be271cb137c371a2ec0363845))


### Documentation

* update URLs from stainlessapi.com to stainless.com ([#65](https://github.com/dodopayments/dodopayments-go/issues/65)) ([52a0d12](https://github.com/dodopayments/dodopayments-go/commit/52a0d1226c64724a704c0bc828e847e7f300768c))

## 1.0.0 (2025-02-23)

Full Changelog: [v0.24.0...v1.0.0](https://github.com/dodopayments/dodopayments-go/compare/v0.24.0...v1.0.0)

### Features

* **api:** updated config and updated version to v1.0.0 ([#63](https://github.com/dodopayments/dodopayments-go/issues/63)) ([6aeee58](https://github.com/dodopayments/dodopayments-go/commit/6aeee580859e4bc3b4e7e20945b0479914fad2d7))


### Chores

* **internal:** codegen related update ([#61](https://github.com/dodopayments/dodopayments-go/issues/61)) ([6d0094f](https://github.com/dodopayments/dodopayments-go/commit/6d0094f97fbdf6fc8c7cf3a882608990005f84c5))

## 0.24.0 (2025-02-15)

Full Changelog: [v0.22.1...v0.24.0](https://github.com/dodopayments/dodopayments-go/compare/v0.22.1...v0.24.0)

### Features

* **api:** added discount apis ([#59](https://github.com/dodopayments/dodopayments-go/issues/59)) ([e05b567](https://github.com/dodopayments/dodopayments-go/commit/e05b56738825f46f54be61c11f8f24cd9b66d1c9))
* **api:** openapi spec changes ([#58](https://github.com/dodopayments/dodopayments-go/issues/58)) ([158f08f](https://github.com/dodopayments/dodopayments-go/commit/158f08f2eb9498764b0a2733fee4f6efad977f26))


### Bug Fixes

* **client:** don't truncate manually specified filenames ([#57](https://github.com/dodopayments/dodopayments-go/issues/57)) ([141d409](https://github.com/dodopayments/dodopayments-go/commit/141d4098b8ec71fbea19bbffae09f76fff2c7383))
* do not call path.Base on ContentType ([#55](https://github.com/dodopayments/dodopayments-go/issues/55)) ([5632b38](https://github.com/dodopayments/dodopayments-go/commit/5632b38d8c6da3829adb93ec340339a45dc2358b))

## 0.22.1 (2025-02-11)

Full Changelog: [v0.22.0...v0.22.1](https://github.com/dodopayments/dodopayments-go/compare/v0.22.0...v0.22.1)

### Features

* **api:** manual updates ([#53](https://github.com/dodopayments/dodopayments-go/issues/53)) ([9e33be2](https://github.com/dodopayments/dodopayments-go/commit/9e33be29da04c57bccd00a710b8eb4eeca07d0ca))


### Bug Fixes

* fix early cancel when RequestTimeout is provided for streaming requests ([#51](https://github.com/dodopayments/dodopayments-go/issues/51)) ([aba5c84](https://github.com/dodopayments/dodopayments-go/commit/aba5c84542dedea35df5742259ae4ef5d8959e1c))

## 0.22.0 (2025-02-06)

Full Changelog: [v0.20.2...v0.22.0](https://github.com/dodopayments/dodopayments-go/compare/v0.20.2...v0.22.0)

### Features

* **api:** updated API changes for v0.22.0 ([#49](https://github.com/dodopayments/dodopayments-go/issues/49)) ([4227b4e](https://github.com/dodopayments/dodopayments-go/commit/4227b4e9f4e9b52e23e771332cad77a29f9130b4))
* **client:** send `X-Stainless-Timeout` header ([#46](https://github.com/dodopayments/dodopayments-go/issues/46)) ([820c6d1](https://github.com/dodopayments/dodopayments-go/commit/820c6d165a7eecffda381ccfa706975627d151d8))


### Chores

* add UnionUnmarshaler for responses that are interfaces ([#48](https://github.com/dodopayments/dodopayments-go/issues/48)) ([c9c8181](https://github.com/dodopayments/dodopayments-go/commit/c9c81816a27fc6fcb8d899bb58471bd28544bf45))

## 0.20.2 (2025-02-01)

Full Changelog: [v0.20.1...v0.20.2](https://github.com/dodopayments/dodopayments-go/compare/v0.20.1...v0.20.2)

### Bug Fixes

* fix unicode encoding for json ([#42](https://github.com/dodopayments/dodopayments-go/issues/42)) ([315b144](https://github.com/dodopayments/dodopayments-go/commit/315b144ae3cfe253451c5dcb1ed0a291f5edcace))


### Documentation

* document raw responses ([#44](https://github.com/dodopayments/dodopayments-go/issues/44)) ([4ecb25e](https://github.com/dodopayments/dodopayments-go/commit/4ecb25eb69520af6ac6e77694aebd71bc3f8792a))

## 0.20.1 (2025-01-29)

Full Changelog: [v0.19.0...v0.20.1](https://github.com/dodopayments/dodopayments-go/compare/v0.19.0...v0.20.1)

### Features

* **api:** manual updates ([#40](https://github.com/dodopayments/dodopayments-go/issues/40)) ([63f43f0](https://github.com/dodopayments/dodopayments-go/commit/63f43f0d8f540ba057aaf887ed27b2f98ac6a6fe))


### Chores

* refactor client tests ([#38](https://github.com/dodopayments/dodopayments-go/issues/38)) ([2c48da1](https://github.com/dodopayments/dodopayments-go/commit/2c48da169b57653544caf7e0041dc5f38a4a386e))

## 0.19.0 (2025-01-23)

Full Changelog: [v0.18.0...v0.19.0](https://github.com/dodopayments/dodopayments-go/compare/v0.18.0...v0.19.0)

### Features

* **api:** added archive product api ([#31](https://github.com/dodopayments/dodopayments-go/issues/31)) ([c35157f](https://github.com/dodopayments/dodopayments-go/commit/c35157fa4b6fc5c4a1dc88b5600fb0cf0f5fadbc))
* **api:** manual updates ([#35](https://github.com/dodopayments/dodopayments-go/issues/35)) ([21343c9](https://github.com/dodopayments/dodopayments-go/commit/21343c9d032d598640b5a6ae765840669b9556a1))
* **api:** manual updates ([#36](https://github.com/dodopayments/dodopayments-go/issues/36)) ([768e7ad](https://github.com/dodopayments/dodopayments-go/commit/768e7adf65e57bebcd7444c7a88f362fdcc1ad4c))


### Bug Fixes

* fix apijson.Port for embedded structs ([#33](https://github.com/dodopayments/dodopayments-go/issues/33)) ([27f05fb](https://github.com/dodopayments/dodopayments-go/commit/27f05fb18f90fa5ca4a8569cac9f93c9077252cc))
* fix apijson.Port for embedded structs ([#34](https://github.com/dodopayments/dodopayments-go/issues/34)) ([bc00fd4](https://github.com/dodopayments/dodopayments-go/commit/bc00fd4d4689e7d92c945fbae5ea0b4062516e63))

## 0.18.0 (2025-01-20)

Full Changelog: [v0.17.0...v0.18.0](https://github.com/dodopayments/dodopayments-go/compare/v0.17.0...v0.18.0)

### Features

* **api:** updated openapi sepc ([#28](https://github.com/dodopayments/dodopayments-go/issues/28)) ([45929e2](https://github.com/dodopayments/dodopayments-go/commit/45929e2b4c0050d95253ba43243d912ed2265bda))

## 0.17.0 (2025-01-16)

Full Changelog: [v0.16.1...v0.17.0](https://github.com/dodopayments/dodopayments-go/compare/v0.16.1...v0.17.0)

### Features

* **api:** added filter apis ([#25](https://github.com/dodopayments/dodopayments-go/issues/25)) ([6a4478d](https://github.com/dodopayments/dodopayments-go/commit/6a4478d67c115aa5b918ad284c0629f7ae979a59))

## 0.16.1 (2025-01-11)

Full Changelog: [v0.15.1...v0.16.1](https://github.com/dodopayments/dodopayments-go/compare/v0.15.1...v0.16.1)

### Features

* **api:** updated openapi spec ([#23](https://github.com/dodopayments/dodopayments-go/issues/23)) ([0afaa8f](https://github.com/dodopayments/dodopayments-go/commit/0afaa8fe5c0301fd6f1edc492115fe8ebf6477dc))


### Chores

* **internal:** codegen related update ([#21](https://github.com/dodopayments/dodopayments-go/issues/21)) ([fc19638](https://github.com/dodopayments/dodopayments-go/commit/fc19638e88ba88f5fe4410bc68e6ac4b754bb657))

## 0.15.1 (2025-01-03)

Full Changelog: [v0.14.1...v0.15.1](https://github.com/dodopayments/dodopayments-go/compare/v0.14.1...v0.15.1)

### Features

* **api:** added invoice api and update openapi spec ([#19](https://github.com/dodopayments/dodopayments-go/issues/19)) ([d7ed6f9](https://github.com/dodopayments/dodopayments-go/commit/d7ed6f909937e21ba8b606b6c411502e18707d09))


### Chores

* **internal:** codegen related update ([#17](https://github.com/dodopayments/dodopayments-go/issues/17)) ([1dc57c4](https://github.com/dodopayments/dodopayments-go/commit/1dc57c46e58bb899a2b79aad047e7b4e9f857815))

## 0.14.1 (2024-12-29)

Full Changelog: [v0.14.0...v0.14.1](https://github.com/dodopayments/dodopayments-go/compare/v0.14.0...v0.14.1)

### Features

* **api:** manual updates ([#14](https://github.com/dodopayments/dodopayments-go/issues/14)) ([385fd53](https://github.com/dodopayments/dodopayments-go/commit/385fd53b0647839a6c347e3fd7899a2eb26414e2))

## 0.14.0 (2024-12-25)

Full Changelog: [v0.13.2...v0.14.0](https://github.com/dodopayments/dodopayments-go/compare/v0.13.2...v0.14.0)

### Features

* **api:** updated openapi spec for License Keys ([#11](https://github.com/dodopayments/dodopayments-go/issues/11)) ([de4f0cb](https://github.com/dodopayments/dodopayments-go/commit/de4f0cbe4b80b5909a00e6b4b01314a1b79a31d0))

## 0.13.2 (2024-12-21)

Full Changelog: [v0.12.0...v0.13.2](https://github.com/dodopayments/dodopayments-go/compare/v0.12.0...v0.13.2)

### Chores

* **internal:** codegen related update ([#8](https://github.com/dodopayments/dodopayments-go/issues/8)) ([a84732d](https://github.com/dodopayments/dodopayments-go/commit/a84732d9c90f3921c995cbe9f239ed1485f4ac69))

## 0.12.0 (2024-12-17)

Full Changelog: [v0.11.1...v0.12.0](https://github.com/dodopayments/dodopayments-go/compare/v0.11.1...v0.12.0)

### Features

* **api:** api update ([#4](https://github.com/dodopayments/dodopayments-go/issues/4)) ([d16f93a](https://github.com/dodopayments/dodopayments-go/commit/d16f93a17a91fdc1bb4549f347c1ffb11cc1a849))
* **api:** updated openapi methods ([#6](https://github.com/dodopayments/dodopayments-go/issues/6)) ([ad682de](https://github.com/dodopayments/dodopayments-go/commit/ad682de9a3cf90c61423b4c048d2aedfd4e41c92))

## 0.11.1 (2024-12-16)

Full Changelog: [v0.0.1-alpha.0...v0.11.1](https://github.com/dodopayments/dodopayments-go/compare/v0.0.1-alpha.0...v0.11.1)

### Features

* **api:** update via SDK Studio ([3030a4e](https://github.com/dodopayments/dodopayments-go/commit/3030a4eb16daa9093803c344ebde44971dd23dbf))
* **api:** update via SDK Studio ([d55f912](https://github.com/dodopayments/dodopayments-go/commit/d55f9127ee6a387b86ad98b5631504ec53e304dc))
* **api:** update via SDK Studio ([0ee6ea9](https://github.com/dodopayments/dodopayments-go/commit/0ee6ea90cd0bc866b76e2582c105056a06b09d6f))
* **api:** update via SDK Studio ([de430a4](https://github.com/dodopayments/dodopayments-go/commit/de430a447bdb48787f72e54cce9e6cc1b589fa44))
* **api:** update via SDK Studio ([77666d6](https://github.com/dodopayments/dodopayments-go/commit/77666d6e7051e6374b45bfca909ae4104ca84546))
* **api:** update via SDK Studio ([4206df9](https://github.com/dodopayments/dodopayments-go/commit/4206df9eac51b6ec1ccb1537c56db98f092cc899))
* **api:** update via SDK Studio ([26fc816](https://github.com/dodopayments/dodopayments-go/commit/26fc816430d73f0cc361a36d3954e7a782e23690))


### Chores

* configure new SDK language ([3234950](https://github.com/dodopayments/dodopayments-go/commit/3234950c15a41f39374cc21dd797ce5ca36b9465))
* go live ([#1](https://github.com/dodopayments/dodopayments-go/issues/1)) ([f57eaa9](https://github.com/dodopayments/dodopayments-go/commit/f57eaa9aca5cc85f3808e864a1c26966b4b7b609))
