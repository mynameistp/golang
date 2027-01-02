// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

/// @title Counter
/// @notice 一个可增减、可重置的计数器合约。
/// @dev 设计要点：
///      - 所有状态变更都会触发事件，方便链下监听与索引。
///      - 越界操作使用自定义错误（custom error）而非 require 字符串，节省 gas 且语义更清晰。
///      - 计数器设置上限，防止无限增长导致的存储膨胀。
contract Counter {
    /// @notice 当前计数值。
    uint256 public number;

    /// @notice 计数值上限，达到上限后 increment 将 revert。
    uint256 public immutable maxNumber;

    /// @notice 计数值超过上限。
    error CounterOverflow(uint256 current, uint256 max);

    /// @notice 计数值已为 0，无法继续减少。
    error CounterUnderflow();

    /// @notice 计数值被增加。
    event NumberIncremented(uint256 indexed newNumber, uint256 amount);

    /// @notice 计数值被减少。
    event NumberDecremented(uint256 indexed newNumber, uint256 amount);

    /// @notice 计数值被直接设置。
    event NumberSet(uint256 indexed newNumber);

    /// @notice 计数值被重置为 0。
    event NumberReset();

    /// @param initialValue 部署时的初始计数值，不得超过上限。
    /// @param maxValue 计数值上限。
    constructor(uint256 initialValue, uint256 maxValue) {
        require(initialValue <= maxValue, "initialValue exceeds maxValue");
        number = initialValue;
        maxNumber = maxValue;
        emit NumberSet(initialValue);
    }

    /// @notice 计数值加一。
    function increment() external {
        _add(1);
    }

    /// @notice 计数值加上指定数量。
    /// @param amount 增加量，不能为 0。
    function incrementBy(uint256 amount) external {
        require(amount > 0, "amount must be greater than 0");
        _add(amount);
    }

    /// @notice 计数值减一。
    function decrement() external {
        if (number == 0) revert CounterUnderflow();
        unchecked {
            number -= 1;
        }
        emit NumberDecremented(number, 1);
    }

    /// @notice 直接设置计数值。
    /// @param newNumber 新的计数值，不得超过上限。
    function setNumber(uint256 newNumber) external {
        require(newNumber <= maxNumber, "newNumber exceeds maxNumber");
        number = newNumber;
        emit NumberSet(newNumber);
    }

    /// @notice 将计数值重置为 0。
    function reset() external {
        number = 0;
        emit NumberReset();
    }

    /// @dev 内部统一处理加法，越界时抛出自定义错误。
    function _add(uint256 amount) private {
        uint256 newNumber = number + amount;
        if (newNumber > maxNumber) revert CounterOverflow(number, maxNumber);
        number = newNumber;
        emit NumberIncremented(newNumber, amount);
    }
}
