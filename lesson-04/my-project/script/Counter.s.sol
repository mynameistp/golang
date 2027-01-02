// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

import {Script} from "forge-std/Script.sol";
import {Counter} from "../src/Counter.sol";

/// @notice 部署 Counter 合约。
/// @dev 可通过环境变量 INIT_VALUE / MAX_VALUE 定制初始值与上限，默认 0 / 1000。
contract CounterScript is Script {
    Counter public counter;

    uint256 constant DEFAULT_INIT_VALUE = 0;
    uint256 constant DEFAULT_MAX_VALUE = 1000;

    function setUp() public {}

    function run() public {
        uint256 initValue = vm.envOr("INIT_VALUE", DEFAULT_INIT_VALUE);
        uint256 maxValue = vm.envOr("MAX_VALUE", DEFAULT_MAX_VALUE);

        vm.startBroadcast();

        counter = new Counter(initValue, maxValue);

        vm.stopBroadcast();
    }
}
