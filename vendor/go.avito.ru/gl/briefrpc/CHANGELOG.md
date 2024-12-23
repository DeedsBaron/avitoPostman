# Changelog

## 1.1.1 - 2024-11-11

### Changed

- Updated version of `gl/transport-http` to `v2.15.0`

## 1.1.0 - 2024-10-17

### Added

- Method timeouts added

## 1.0.4 - 2024-10-10

### Changed

- Updated version of `gl/transport-http` to `v2.13.2`

## 1.0.3 - 2024-10-08

### Changed

- Updated version of `gl/json-http-protocol` to `v3.6.2`

## 1.0.2 - 2024-10-07

### Changed

- Updated version of `gl/transport-http` to `v2.13.1`

## 1.0.1 - 2024-10-04

### Changed

- Updated version of `gl/transport-http` to `v2.13.0`
- Updated version of `gl/json-http-protocol` to `v3.6.1`

## 1.0.0, 0.3.7 - 2024-09-25

### Changed

- Changed the way duration metric is written in `handleWithMetricsMW`, wrap it in defer func for correct send in panic cases  

## 0.3.6 - 2024-07-22

### Updated

- Updated version of `gl/json-http-protocol` to `v3.6.0`

## 0.3.5 - 2024-07-10

### Updated

- Updated version of `gl/transport-http` to `v2.12.0`

## 0.3.4 - 2024-07-05

### Updated

- Updated version of `gl/transport-http` to `v2.12.0`

## 0.3.3 - 2024-06-24

### Updated

- Updated version of `gl/json-http-protocol` to `v3.5.0`

## 0.3.2 - 2024-05-14

### Updated

- Updated version of `gl/transport-http` to `v2.11.1`

## 0.3.1 - 2024-04-22

### Updated

- Updated version of `gl/transport-http` to `v2.11.0`

## 0.3.0 - 2024-01-09

### Added

- Added possibility of sending server API metrics (like in platform.ServerMW)
  when instance of Metrics passed
- Added common way of middleware definition inside library

## 0.2.0 - 2023-12-20

### Changed

- Changed signature of `WithRecommendedClientSettings` and `WithRecommendedServerSettings`
  to receive structure with dependencies

## 0.1.0 - 2023-12-15

### Added

- Initial version
